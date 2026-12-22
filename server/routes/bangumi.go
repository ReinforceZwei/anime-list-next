package routes

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"golang.org/x/sync/singleflight"
)

const (
	bangumiBaseURL   = "https://api.bgm.tv"
	bangumiCacheTTL  = 24 * time.Hour
	bangumiUpstream  = 15 * time.Second
	bangumiCacheColl = "bangumiCache"
	bangumiTagLimit  = 8
)

// BangumiRoutes proxies Bangumi subject metadata for the metadata modal.
type BangumiRoutes struct {
	app       core.App
	userAgent string
	baseURL   string
	client    *http.Client
	group     singleflight.Group
}

func NewBangumiRoutes(app core.App, version, commit string) *BangumiRoutes {
	return &BangumiRoutes{
		app:       app,
		userAgent: BuildUserAgent(version, commit),
		baseURL:   bangumiBaseURL,
		client:    &http.Client{Timeout: bangumiUpstream},
	}
}

func (r *BangumiRoutes) Register(se *core.ServeEvent) {
	g := se.Router.Group("/api/bangumi")
	g.Bind(apis.RequireAuth())
	g.GET("/subject", r.subject)
}

// BangumiSubject is the subset of a Bangumi subject the metadata modal shows.
type BangumiSubject struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	NameCN      string   `json:"nameCn,omitempty"`
	Summary     string   `json:"summary,omitempty"`
	Date        string   `json:"date,omitempty"`
	Platform    string   `json:"platform,omitempty"`
	Episodes    int      `json:"episodes"`
	Image       string   `json:"image,omitempty"`
	Score       float64  `json:"score"`
	Rank        int      `json:"rank"`
	RatingTotal int      `json:"ratingTotal"`
	NSFW        bool     `json:"nsfw"`
	Tags        []string `json:"tags"`
}

type upstreamSubject struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	NameCN        string `json:"name_cn"`
	Summary       string `json:"summary"`
	Date          string `json:"date"`
	Platform      string `json:"platform"`
	Eps           int    `json:"eps"`
	TotalEpisodes int    `json:"total_episodes"`
	Images        struct {
		Common string `json:"common"`
		Large  string `json:"large"`
	} `json:"images"`
	Rating struct {
		Score float64 `json:"score"`
		Rank  int     `json:"rank"`
		Total int     `json:"total"`
	} `json:"rating"`
	NSFW bool `json:"nsfw"`
	Tags []struct {
		Name string `json:"name"`
	} `json:"tags"`
}

func shapeSubject(raw upstreamSubject) BangumiSubject {
	episodes := raw.Eps
	if episodes == 0 {
		episodes = raw.TotalEpisodes
	}
	image := raw.Images.Common
	if image == "" {
		image = raw.Images.Large
	}
	tags := make([]string, 0, bangumiTagLimit)
	for _, tag := range raw.Tags {
		name := strings.TrimSpace(tag.Name)
		if name == "" {
			continue
		}
		tags = append(tags, name)
		if len(tags) == bangumiTagLimit {
			break
		}
	}
	return BangumiSubject{
		ID:          raw.ID,
		Name:        raw.Name,
		NameCN:      raw.NameCN,
		Summary:     strings.TrimSpace(raw.Summary),
		Date:        raw.Date,
		Platform:    raw.Platform,
		Episodes:    episodes,
		Image:       image,
		Score:       raw.Rating.Score,
		Rank:        raw.Rating.Rank,
		RatingTotal: raw.Rating.Total,
		NSFW:        raw.NSFW,
		Tags:        tags,
	}
}

func (r *BangumiRoutes) subject(e *core.RequestEvent) error {
	id, err := strconv.Atoi(strings.TrimSpace(e.Request.URL.Query().Get("id")))
	if err != nil || id <= 0 {
		return e.JSON(http.StatusBadRequest, map[string]string{"error": "invalid subject id"})
	}
	key := fmt.Sprintf("bangumi:subject:%d", id)
	if body, ok := r.loadCache(key, true); ok {
		e.Response.Header().Set("X-Bangumi-Cache", "fresh")
		return writeRawJSON(e, http.StatusOK, body)
	}

	value, err, _ := r.group.Do(key, func() (any, error) {
		if body, ok := r.loadCache(key, true); ok {
			return body, nil
		}
		subject, status, retry, fetchErr := r.fetchSubject(e.Request.Context(), id)
		if fetchErr != nil {
			return bangumiFetchError{status: status, retry: retry, err: fetchErr}, nil
		}
		body, marshalErr := json.Marshal(subject)
		if marshalErr != nil {
			return bangumiFetchError{status: http.StatusBadGateway, err: marshalErr}, nil
		}
		r.saveCache(key, body)
		return body, nil
	})
	if err != nil {
		return e.JSON(http.StatusBadGateway, map[string]string{"error": "bangumi unavailable"})
	}
	if failed, ok := value.(bangumiFetchError); ok {
		if stale, hit := r.loadCache(key, false); hit {
			e.Response.Header().Set("X-Bangumi-Cache", "stale")
			if failed.retry != "" {
				e.Response.Header().Set("Retry-After", failed.retry)
			}
			return writeRawJSON(e, http.StatusOK, stale)
		}
		if failed.retry != "" {
			e.Response.Header().Set("Retry-After", failed.retry)
		}
		status := failed.status
		if status == 0 {
			status = http.StatusBadGateway
		}
		return e.JSON(status, map[string]string{"error": "bangumi unavailable"})
	}
	body, _ := value.([]byte)
	e.Response.Header().Set("X-Bangumi-Cache", "fresh")
	return writeRawJSON(e, http.StatusOK, body)
}

type bangumiFetchError struct {
	status int
	retry  string
	err    error
}

func (r *BangumiRoutes) fetchSubject(ctx context.Context, id int) (BangumiSubject, int, string, error) {
	url := fmt.Sprintf("%s/v0/subjects/%d", strings.TrimRight(r.baseURL, "/"), id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return BangumiSubject{}, http.StatusBadGateway, "", err
	}
	req.Header.Set("User-Agent", r.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		return BangumiSubject{}, http.StatusBadGateway, "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return BangumiSubject{}, http.StatusBadGateway, "", err
	}
	retry := resp.Header.Get("Retry-After")
	if resp.StatusCode == http.StatusNotFound {
		return BangumiSubject{}, http.StatusNotFound, "", fmt.Errorf("subject not found")
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return BangumiSubject{}, http.StatusTooManyRequests, retry, fmt.Errorf("rate limited")
	}
	if resp.StatusCode != http.StatusOK {
		return BangumiSubject{}, http.StatusBadGateway, retry, fmt.Errorf("upstream status %d", resp.StatusCode)
	}
	var raw upstreamSubject
	if err := json.Unmarshal(body, &raw); err != nil || raw.ID == 0 {
		return BangumiSubject{}, http.StatusBadGateway, "", fmt.Errorf("invalid subject payload")
	}
	return shapeSubject(raw), http.StatusOK, "", nil
}

func (r *BangumiRoutes) loadCache(key string, freshOnly bool) ([]byte, bool) {
	if r.app == nil {
		return nil, false
	}
	rec, err := r.app.FindFirstRecordByFilter(
		bangumiCacheColl,
		"cacheKey = {:cacheKey}",
		dbx.Params{"cacheKey": key},
	)
	if err != nil || rec == nil {
		return nil, false
	}
	data := rec.GetString("responseData")
	if data == "" {
		return nil, false
	}
	if freshOnly {
		now := time.Now().UTC().Format("2006-01-02 15:04:05.000Z")
		if rec.GetString("expiresAt") <= now {
			return nil, false
		}
	}
	return []byte(data), true
}

func (r *BangumiRoutes) saveCache(key string, body []byte) {
	if r.app == nil || len(body) == 0 {
		return
	}
	expiry := time.Now().Add(bangumiCacheTTL).UTC().Format("2006-01-02 15:04:05.000Z")
	existing, err := r.app.FindFirstRecordByFilter(
		bangumiCacheColl,
		"cacheKey = {:cacheKey}",
		dbx.Params{"cacheKey": key},
	)
	if err != nil || existing == nil {
		col, err := r.app.FindCollectionByNameOrId(bangumiCacheColl)
		if err != nil {
			r.app.Logger().Error("bangumi cache collection missing", "error", err)
			return
		}
		rec := core.NewRecord(col)
		rec.Set("cacheKey", key)
		rec.Set("responseData", string(body))
		rec.Set("expiresAt", expiry)
		if err := r.app.Save(rec); err != nil {
			r.app.Logger().Error("failed to save bangumi cache", "cacheKey", key, "error", err)
		}
		return
	}
	existing.Set("responseData", string(body))
	existing.Set("expiresAt", expiry)
	if err := r.app.Save(existing); err != nil {
		r.app.Logger().Error("failed to update bangumi cache", "cacheKey", key, "error", err)
	}
}
