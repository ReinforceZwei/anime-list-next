package routes

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"golang.org/x/sync/singleflight"

	"github.com/ReinforceZwei/anime-list-next/server/bangumi"
)

const (
	anibtBaseURL   = "https://anibt.net"
	anibtCacheTTL  = 15 * time.Minute
	anibtUpstream  = 20 * time.Second
	anibtCacheColl = "anibtCache"
)

// AnibtRoutes proxies AniBT's season chart and attaches Bangumi→TMDb mappings.
type AnibtRoutes struct {
	app       core.App
	tmdb      *TmdbRoutes
	mapping   *bangumi.Store
	userAgent string
	baseURL   string
	client    *http.Client
	group     singleflight.Group
}

func NewAnibtRoutes(app core.App, tmdbRoutes *TmdbRoutes, version, commit string) *AnibtRoutes {
	return &AnibtRoutes{
		app:       app,
		tmdb:      tmdbRoutes,
		mapping:   bangumi.NewStore(),
		userAgent: BuildUserAgent(version, commit),
		baseURL:   anibtBaseURL,
		client:    &http.Client{Timeout: anibtUpstream},
	}
}

func (r *AnibtRoutes) Register(se *core.ServeEvent) {
	if r.mapping != nil {
		r.mapping.Start(r.app, r.userAgent)
	}
	g := se.Router.Group("/api/anibt")
	g.Bind(apis.RequireAuth())
	g.GET("/seasons", r.seasons)
}

type SeasonTitle struct {
	Primary            string `json:"primary,omitempty"`
	Chinese            string `json:"chinese,omitempty"`
	ChineseTraditional string `json:"chineseTraditional,omitempty"`
	English            string `json:"english,omitempty"`
	Japanese           string `json:"japanese,omitempty"`
}

type SeasonTmdb struct {
	TmdbID           int    `json:"tmdbId"`
	TmdbSeasonNumber int    `json:"tmdbSeasonNumber"`
	TmdbMediaType    string `json:"tmdbMediaType"`
}

type SeasonItem struct {
	BgmID        int         `json:"bgmId"`
	Title        SeasonTitle `json:"title"`
	Cover        string      `json:"cover,omitempty"`
	PremiereDate *string     `json:"premiereDate"`
	Weekday      *int        `json:"weekday"`
	Episodes     int         `json:"episodes"`
	Rating       float64     `json:"rating"`
	Kind         string      `json:"kind,omitempty"`
	Tmdb         *SeasonTmdb `json:"tmdb"`
}

type SeasonResponse struct {
	Season           string       `json:"season"`
	CurrentSeason    string       `json:"currentSeason"`
	AvailableSeasons []string     `json:"availableSeasons"`
	Items            []SeasonItem `json:"items"`
	Stale            bool         `json:"stale,omitempty"`
}

type upstreamEnvelope struct {
	OK   bool         `json:"ok"`
	Data upstreamData `json:"data"`
}

type upstreamData struct {
	CurrentSeason    string            `json:"currentSeason"`
	RequestedSeason  string            `json:"requestedSeason"`
	AvailableSeasons []string          `json:"availableSeasons"`
	ByWeekday        []upstreamWeekday `json:"byWeekday"`
}

type upstreamWeekday struct {
	Animes []upstreamAnime `json:"animes"`
}

type upstreamAnime struct {
	BgmID        int         `json:"bgmId"`
	Cover        string      `json:"cover"`
	Title        SeasonTitle `json:"title"`
	Episodes     int         `json:"episodes"`
	Rating       float64     `json:"rating"`
	Weekday      *int        `json:"weekday"`
	PremiereDate *string     `json:"premiereDate"`
	Kind         string      `json:"kind"`
}

type seasonResult struct {
	body       []byte
	status     int
	retryAfter string
	stale      bool
}

func (r *AnibtRoutes) seasons(e *core.RequestEvent) error {
	label, ok := NormalizeSeason(e.Request.URL.Query().Get("season"))
	if !ok {
		return e.JSON(http.StatusBadRequest, map[string]string{"error": "invalid season"})
	}
	key := seasonCacheKey(label)
	if body, fresh := r.loadCache(key); fresh {
		e.Response.Header().Set("X-Anibt-Cache", "fresh")
		return writeRawJSON(e, http.StatusOK, body)
	}

	v, _, _ := r.group.Do(key, func() (any, error) {
		if body, fresh := r.loadCache(key); fresh {
			return seasonResult{body: body, status: http.StatusOK}, nil
		}
		payload, status, retryAfter, err := r.build(e.Request.Context(), label)
		if err != nil {
			if status != http.StatusBadRequest {
				if stale, ok := r.loadCacheAny(key); ok {
					var resp SeasonResponse
					if json.Unmarshal(stale, &resp) == nil {
						resp.Stale = true
						encoded, mErr := json.Marshal(resp)
						if mErr == nil {
							return seasonResult{body: encoded, status: http.StatusBadGateway, retryAfter: retryAfter, stale: true}, nil
						}
					}
				}
			}
			if status == 0 {
				status = http.StatusBadGateway
			}
			encoded, _ := json.Marshal(map[string]string{"error": err.Error()})
			return seasonResult{body: encoded, status: status, retryAfter: retryAfter}, nil
		}
		body, err := json.Marshal(payload)
		if err != nil {
			encoded, _ := json.Marshal(map[string]string{"error": "failed to encode season"})
			return seasonResult{body: encoded, status: http.StatusBadGateway}, nil
		}
		r.saveCache(key, body)
		if label == "" && payload.Season != "" {
			r.saveCache(seasonCacheKey(payload.Season), body)
		}
		return seasonResult{body: body, status: http.StatusOK}, nil
	})

	res, ok := v.(seasonResult)
	if !ok || len(res.body) == 0 {
		return e.JSON(http.StatusBadGateway, map[string]string{"error": "season data unavailable"})
	}
	if res.retryAfter != "" {
		e.Response.Header().Set("Retry-After", res.retryAfter)
	}
	if res.stale {
		e.Response.Header().Set("X-Anibt-Cache", "stale")
	}
	return writeRawJSON(e, res.status, res.body)
}

func seasonCacheKey(label string) string {
	if label == "" {
		return "anibt:seasons:current"
	}
	return "anibt:seasons:" + label
}

func (r *AnibtRoutes) build(ctx context.Context, label string) (*SeasonResponse, int, string, error) {
	data, status, retryAfter, err := r.fetchUpstream(ctx, label)
	if err != nil {
		return nil, status, retryAfter, err
	}
	resp := r.enrich(ctx, label, data)
	if err := ctx.Err(); err != nil {
		return nil, http.StatusBadGateway, "", fmt.Errorf("anibt upstream unavailable")
	}
	return resp, http.StatusOK, "", nil
}

func (r *AnibtRoutes) fetchUpstream(ctx context.Context, label string) (*upstreamData, int, string, error) {
	base := r.baseURL
	if base == "" {
		base = anibtBaseURL
	}
	endpoint := base + "/api/seasons/anime"
	if label != "" {
		endpoint += "?season=" + url.QueryEscape(label)
	}
	reqCtx, cancel := context.WithTimeout(ctx, anibtUpstream)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, http.StatusBadGateway, "", fmt.Errorf("anibt upstream unavailable")
	}
	req.Header.Set("User-Agent", r.userAgent)
	req.Header.Set("Accept", "application/json")
	client := r.client
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, http.StatusBadGateway, "", fmt.Errorf("anibt upstream unavailable")
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return nil, http.StatusBadGateway, "", fmt.Errorf("anibt upstream unavailable")
	}
	retryAfter := res.Header.Get("Retry-After")
	switch res.StatusCode {
	case http.StatusOK:
		var envelope upstreamEnvelope
		if err := json.Unmarshal(body, &envelope); err != nil {
			return nil, http.StatusBadGateway, retryAfter, fmt.Errorf("anibt upstream unavailable")
		}
		empty := envelope.Data.CurrentSeason == "" && envelope.Data.RequestedSeason == "" && len(envelope.Data.ByWeekday) == 0
		if !envelope.OK && empty {
			return nil, http.StatusBadGateway, retryAfter, fmt.Errorf("anibt upstream unavailable")
		}
		return &envelope.Data, http.StatusOK, "", nil
	case http.StatusBadRequest:
		return nil, http.StatusBadRequest, "", fmt.Errorf("invalid season")
	case http.StatusTooManyRequests:
		return nil, http.StatusTooManyRequests, retryAfter, fmt.Errorf("anibt rate limited")
	default:
		return nil, http.StatusBadGateway, retryAfter, fmt.Errorf("anibt upstream status %d", res.StatusCode)
	}
}

func (r *AnibtRoutes) enrich(ctx context.Context, requested string, data *upstreamData) *SeasonResponse {
	flat := make([]upstreamAnime, 0)
	for _, group := range data.ByWeekday {
		flat = append(flat, group.Animes...)
	}
	items := make([]SeasonItem, len(flat))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for i, anime := range flat {
		wg.Add(1)
		go func(i int, anime upstreamAnime) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}
			items[i] = r.toItem(anime)
		}(i, anime)
	}
	wg.Wait()
	out := make([]SeasonItem, 0, len(items))
	for _, item := range items {
		if item.BgmID == 0 {
			continue
		}
		out = append(out, item)
	}
	season := data.RequestedSeason
	if season == "" {
		season = requested
	}
	if season == "" {
		season = data.CurrentSeason
	}
	available := data.AvailableSeasons
	if available == nil {
		available = []string{}
	}
	return &SeasonResponse{
		Season:           season,
		CurrentSeason:    data.CurrentSeason,
		AvailableSeasons: available,
		Items:            out,
	}
}

func (r *AnibtRoutes) toItem(anime upstreamAnime) SeasonItem {
	item := SeasonItem{
		BgmID:        anime.BgmID,
		Title:        anime.Title,
		Cover:        anime.Cover,
		PremiereDate: blankToNil(anime.PremiereDate),
		Weekday:      anime.Weekday,
		Episodes:     anime.Episodes,
		Rating:       anime.Rating,
		Kind:         anime.Kind,
	}
	if r.mapping == nil || anime.BgmID == 0 {
		return item
	}
	entry, ok := r.mapping.Lookup(anime.BgmID)
	if !ok {
		return item
	}
	entry = r.resolveSeason(anime.BgmID, entry)
	item.Tmdb = &SeasonTmdb{
		TmdbID:           entry.TmdbID,
		TmdbSeasonNumber: entry.TmdbSeasonNumber,
		TmdbMediaType:    entry.TmdbMediaType,
	}
	return item
}

func (r *AnibtRoutes) resolveSeason(bgmID int, entry bangumi.Entry) bangumi.Entry {
	if entry.SeasonExplicit || entry.TmdbMediaType != "tv" || r.tmdb == nil {
		return entry
	}
	tv, err := r.tmdb.TVDetails(entry.TmdbID)
	if err != nil || tv == nil {
		return entry
	}
	seasons := make([]bangumi.SeasonAir, 0, len(tv.Seasons))
	for _, season := range tv.Seasons {
		seasons = append(seasons, bangumi.SeasonAir{Number: season.SeasonNumber, AirDate: season.AirDate})
	}
	number, confident := bangumi.ResolveInferredSeason(entry.Begin, seasons)
	entry.TmdbSeasonNumber = number
	if confident {
		r.mapping.Remember(bgmID, number)
	}
	return entry
}

func blankToNil(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func (r *AnibtRoutes) loadCache(key string) ([]byte, bool) {
	body, fresh, ok := r.readCache(key)
	if !ok || !fresh {
		return nil, false
	}
	return body, true
}

func (r *AnibtRoutes) loadCacheAny(key string) ([]byte, bool) {
	body, _, ok := r.readCache(key)
	return body, ok
}

func (r *AnibtRoutes) readCache(key string) ([]byte, bool, bool) {
	if r.app == nil {
		return nil, false, false
	}
	rec, err := r.app.FindFirstRecordByFilter(
		anibtCacheColl,
		"cacheKey = {:cacheKey}",
		dbx.Params{"cacheKey": key},
	)
	if err != nil || rec == nil {
		return nil, false, false
	}
	data := rec.GetString("responseData")
	if data == "" {
		return nil, false, false
	}
	now := time.Now().UTC().Format("2006-01-02 15:04:05.000Z")
	return []byte(data), rec.GetString("expiresAt") > now, true
}

func (r *AnibtRoutes) saveCache(key string, body []byte) {
	if r.app == nil || len(body) == 0 {
		return
	}
	expiry := time.Now().Add(anibtCacheTTL).UTC().Format("2006-01-02 15:04:05.000Z")
	existing, err := r.app.FindFirstRecordByFilter(
		anibtCacheColl,
		"cacheKey = {:cacheKey}",
		dbx.Params{"cacheKey": key},
	)
	if err != nil || existing == nil {
		col, err := r.app.FindCollectionByNameOrId(anibtCacheColl)
		if err != nil {
			r.app.Logger().Error("anibt cache collection missing", "error", err)
			return
		}
		rec := core.NewRecord(col)
		rec.Set("cacheKey", key)
		rec.Set("responseData", string(body))
		rec.Set("expiresAt", expiry)
		if err := r.app.Save(rec); err != nil {
			r.app.Logger().Error("failed to save anibt cache", "cacheKey", key, "error", err)
		}
		return
	}
	existing.Set("responseData", string(body))
	existing.Set("expiresAt", expiry)
	if err := r.app.Save(existing); err != nil {
		r.app.Logger().Error("failed to update anibt cache", "cacheKey", key, "error", err)
	}
}

func writeRawJSON(e *core.RequestEvent, status int, body []byte) error {
	e.Response.Header().Set("Content-Type", "application/json")
	e.Response.WriteHeader(status)
	_, err := e.Response.Write(body)
	return err
}

var seasonPattern = regexp.MustCompile(`(?i)^(\d{4})(?:([春夏秋冬])|-([a-z]+))$`)

var seasonNames = map[string]string{
	"春": "春", "夏": "夏", "秋": "秋", "冬": "冬",
	"SPRING": "春", "SUMMER": "夏", "FALL": "秋", "AUTUMN": "秋", "WINTER": "冬",
}

// NormalizeSeason accepts an empty value (meaning the current season), a label
// such as 2026秋, or an English form such as 2026-FALL. The result is the
// Chinese label AniBT uses as the canonical season id.
func NormalizeSeason(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", true
	}
	m := seasonPattern.FindStringSubmatch(raw)
	if m == nil {
		return "", false
	}
	token := m[2]
	if token == "" {
		token = strings.ToUpper(m[3])
	}
	suffix, ok := seasonNames[token]
	if !ok {
		return "", false
	}
	return m[1] + suffix, true
}

// ParseRetryAfter reads a Retry-After header value (delta-seconds or HTTP-date).
func ParseRetryAfter(raw string, now time.Time) (time.Duration, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	if seconds, err := strconv.Atoi(raw); err == nil && seconds >= 0 {
		return time.Duration(seconds) * time.Second, true
	}
	if when, err := http.ParseTime(raw); err == nil {
		d := when.Sub(now)
		if d < 0 {
			d = 0
		}
		return d, true
	}
	return 0, false
}
