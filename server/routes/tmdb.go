package routes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	tmdb "github.com/cyruzin/golang-tmdb"
	"golang.org/x/sync/singleflight"
)

const (
	sizePreview  = tmdb.W500
	sizeOriginal = tmdb.Original
)

type TmdbSearchItem struct {
	ID            int    `json:"id"`
	MediaType     string `json:"mediaType"`
	Title         string `json:"title"`
	OriginalTitle string `json:"originalTitle"`
	Overview      string `json:"overview"`
	PosterPath    string `json:"posterPath"`
	Year          string `json:"year"`
}

// TvDetailResponse wraps the raw TMDb TVDetails response with a mediaType field.
// Poster paths are resolved to full URLs before returning.
type TvDetailResponse struct {
	MediaType      string `json:"mediaType"`
	PosterOriginal string `json:"posterOriginal"`
	*tmdb.TVDetails
}

// MovieDetailResponse wraps the raw TMDb MovieDetails response with a mediaType field.
// PosterPath is resolved to a full URL before returning.
type MovieDetailResponse struct {
	MediaType      string `json:"mediaType"`
	PosterOriginal string `json:"posterOriginal"`
	*tmdb.MovieDetails
}

type TmdbRoutes struct {
	client *tmdb.Client
	app    core.App
	sf     singleflight.Group
}

func NewTmdbRoutes(app core.App, apiKey string) (*TmdbRoutes, error) {
	client, err := tmdb.Init(apiKey)
	if err != nil {
		return nil, err
	}
	return &TmdbRoutes{client: client, app: app}, nil
}

func computeExpiry(mediaType string, tvStatus string) time.Time {
	if mediaType == "movie" {
		return time.Now().AddDate(0, 0, 30)
	}
	switch tvStatus {
	case "Ended", "Canceled":
		return time.Now().AddDate(0, 0, 30)
	default:
		return time.Now().Add(24 * time.Hour)
	}
}

func (r *TmdbRoutes) getCached(cacheKey string) (json.RawMessage, bool) {
	now := time.Now().UTC().Format("2006-01-02 15:04:05.000Z")
	record, err := r.app.FindFirstRecordByFilter(
		"tmdbCache",
		"cacheKey = {:cacheKey} && expiresAt > {:now}",
		dbx.Params{"cacheKey": cacheKey, "now": now},
	)
	if err != nil {
		return nil, false
	}
	data := record.GetString("responseData")
	if data == "" {
		return nil, false
	}
	return json.RawMessage(data), true
}

func (r *TmdbRoutes) setCached(cacheKey string, mediaType string, tvStatus string, result any) {
	data, err := json.Marshal(result)
	if err != nil {
		r.app.Logger().Error("failed to marshal response for cache key", "cacheKey", cacheKey, "error", err)
		return
	}
	expiry := computeExpiry(mediaType, tvStatus).UTC().Format("2006-01-02 15:04:05.000Z")

	existing, err := r.app.FindFirstRecordByFilter(
		"tmdbCache",
		"cacheKey = {:cacheKey}",
		dbx.Params{"cacheKey": cacheKey},
	)
	if err != nil {
		// No existing record — create new
		col, err := r.app.FindCollectionByNameOrId("tmdbCache")
		if err != nil {
			r.app.Logger().Error("failed to find tmdbCache collection", "error", err)
			return
		}
		rec := core.NewRecord(col)
		rec.Set("cacheKey", cacheKey)
		rec.Set("responseData", string(data))
		rec.Set("mediaType", mediaType)
		rec.Set("tvStatus", tvStatus)
		rec.Set("expiresAt", expiry)
		if err := r.app.Save(rec); err != nil {
			r.app.Logger().Error("failed to save cache record", "cacheKey", cacheKey, "error", err)
		}
		return
	}

	existing.Set("responseData", string(data))
	existing.Set("tvStatus", tvStatus)
	existing.Set("expiresAt", expiry)
	if err := r.app.Save(existing); err != nil {
		r.app.Logger().Error("failed to update cache record", "cacheKey", cacheKey, "error", err)
	}
}

// TVDetails returns raw TMDb TV details, using the same cache key as
// GET /api/tmdb/detail so a season-page lookup and a later detail view share it.
func (r *TmdbRoutes) TVDetails(id int) (*tmdb.TVDetails, error) {
	if r == nil || r.client == nil || id <= 0 {
		return nil, fmt.Errorf("tmdb client unavailable")
	}
	const lang = "zh-TW"
	cacheKey := fmt.Sprintf("tv:%d:%s", id, lang)
	v, err, _ := r.sf.Do(cacheKey, func() (any, error) {
		if cached, ok := r.getCached(cacheKey); ok {
			var tv tmdb.TVDetails
			if err := json.Unmarshal(cached, &tv); err == nil && tv.ID != 0 {
				return &tv, nil
			}
		}
		tv, err := r.client.GetTVDetails(id, map[string]string{"language": lang})
		if err != nil {
			return nil, err
		}
		r.setCached(cacheKey, "tv", tv.Status, tv)
		return tv, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(*tmdb.TVDetails), nil
}

func (r *TmdbRoutes) Register(se *core.ServeEvent) {
	g := se.Router.Group("/api/tmdb")
	g.Bind(apis.RequireAuth())
	g.GET("/search", r.search)
	g.GET("/detail", r.detail)
}

func langOptions(e *core.RequestEvent) map[string]string {
	lang := e.Request.URL.Query().Get("language")
	if lang == "" {
		lang = "zh-TW"
	}
	return map[string]string{"language": lang}
}

func (r *TmdbRoutes) search(e *core.RequestEvent) error {
	query := e.Request.URL.Query().Get("query")
	if query == "" {
		return e.JSON(http.StatusBadRequest, map[string]string{"error": "query param is required"})
	}

	results, err := r.client.GetSearchMulti(query, langOptions(e))
	if err != nil {
		return e.JSON(http.StatusBadGateway, map[string]string{"error": err.Error()})
	}

	items := make([]TmdbSearchItem, 0)
	for _, result := range results.Results {
		if result.MediaType != "tv" && result.MediaType != "movie" {
			continue
		}

		title := result.Title
		originalTitle := result.OriginalTitle
		year := ""
		if result.MediaType == "tv" {
			title = result.Name
			originalTitle = result.OriginalName
			if len(result.FirstAirDate) >= 4 {
				year = result.FirstAirDate[:4]
			}
		} else {
			if len(result.ReleaseDate) >= 4 {
				year = result.ReleaseDate[:4]
			}
		}

		posterPath := ""
		if result.PosterPath != "" {
			posterPath = tmdb.GetImageURL(result.PosterPath, sizePreview)
		}

		items = append(items, TmdbSearchItem{
			ID:            int(result.ID),
			MediaType:     result.MediaType,
			Title:         title,
			OriginalTitle: originalTitle,
			Overview:      result.Overview,
			PosterPath:    posterPath,
			Year:          year,
		})
	}

	return e.JSON(http.StatusOK, items)
}

func (r *TmdbRoutes) detail(e *core.RequestEvent) error {
	mediaType := e.Request.URL.Query().Get("type")
	idStr := e.Request.URL.Query().Get("id")

	if mediaType == "" || idStr == "" {
		return e.JSON(http.StatusBadRequest, map[string]string{"error": "type and id params are required"})
	}
	if mediaType != "tv" && mediaType != "movie" {
		return e.JSON(http.StatusBadRequest, map[string]string{"error": "type must be tv or movie"})
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		return e.JSON(http.StatusBadRequest, map[string]string{"error": "id must be an integer"})
	}

	lang := e.Request.URL.Query().Get("language")
	if lang == "" {
		lang = "zh-TW"
	}
	cacheKey := fmt.Sprintf("%s:%s:%s", mediaType, idStr, lang)

	// Try cache — stored as raw TMDb response (poster paths unresolved).
	if cached, ok := r.getCached(cacheKey); ok {
		switch mediaType {
		case "movie":
			var movie tmdb.MovieDetails
			if err := json.Unmarshal(cached, &movie); err == nil {
				return e.JSON(http.StatusOK, r.buildMovieResponse(&movie))
			}
		case "tv":
			var tv tmdb.TVDetails
			if err := json.Unmarshal(cached, &tv); err == nil {
				return e.JSON(http.StatusOK, r.buildTvResponse(&tv))
			}
		}
		// Corrupt cache entry — fall through to fresh fetch.
	}

	if mediaType == "movie" {
		movie, err := r.client.GetMovieDetails(id, langOptions(e))
		if err != nil {
			return e.JSON(http.StatusBadGateway, map[string]string{"error": err.Error()})
		}
		// Cache the raw TMDb struct (poster paths NOT yet resolved).
		r.setCached(cacheKey, "movie", "", movie)
		return e.JSON(http.StatusOK, r.buildMovieResponse(movie))
	}

	// TV
	tv, err := r.client.GetTVDetails(id, langOptions(e))
	if err != nil {
		return e.JSON(http.StatusBadGateway, map[string]string{"error": err.Error()})
	}
	r.setCached(cacheKey, "tv", tv.Status, tv)
	return e.JSON(http.StatusOK, r.buildTvResponse(tv))
}

// buildMovieResponse resolves poster paths on a raw TMDb movie struct and
// returns the enriched response with both preview (w500) and original URLs.
func (r *TmdbRoutes) buildMovieResponse(movie *tmdb.MovieDetails) *MovieDetailResponse {
	posterOriginalURL := ""
	if movie.PosterPath != "" {
		posterOriginalURL = tmdb.GetImageURL(movie.PosterPath, sizeOriginal)
		movie.PosterPath = tmdb.GetImageURL(movie.PosterPath, sizePreview)
	}
	return &MovieDetailResponse{MediaType: "movie", PosterOriginal: posterOriginalURL, MovieDetails: movie}
}

// buildTvResponse resolves poster paths on a raw TMDb TV struct and returns
// the enriched response with both preview (w500) and original URLs.
func (r *TmdbRoutes) buildTvResponse(tv *tmdb.TVDetails) *TvDetailResponse {
	posterOriginalURL := ""
	if tv.PosterPath != "" {
		posterOriginalURL = tmdb.GetImageURL(tv.PosterPath, sizeOriginal)
		tv.PosterPath = tmdb.GetImageURL(tv.PosterPath, sizePreview)
	}
	for i := range tv.Seasons {
		if tv.Seasons[i].PosterPath != "" {
			tv.Seasons[i].PosterPath = tmdb.GetImageURL(tv.Seasons[i].PosterPath, sizePreview)
		}
	}
	return &TvDetailResponse{MediaType: "tv", PosterOriginal: posterOriginalURL, TVDetails: tv}
}
