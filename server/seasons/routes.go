package seasons

import (
	"net/http"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

type matchRequest struct {
	TmdbMediaType    string `json:"tmdbMediaType"`
	TmdbID           int    `json:"tmdbId"`
	TmdbSeasonNumber int    `json:"tmdbSeasonNumber"`
	MatchStatus      string `json:"matchStatus"`
}

// RegisterRoutes adds the logged-in season actions. Season rows themselves are
// read through the PocketBase API; these routes are the only writes.
func (s *Service) RegisterRoutes(se *core.ServeEvent) {
	group := se.Router.Group("/api/seasons")
	group.Bind(apis.RequireAuth())
	group.POST("/{key}/refresh", s.refresh)
	group.POST("/entries/{id}/match", s.setMatch)
}

func (s *Service) refresh(e *core.RequestEvent) error {
	key := e.Request.PathValue("key")
	if !ValidSeasonKey(key) {
		return e.BadRequestError("season key must be YYYYMM for January, April, July, or October", nil)
	}
	status, wait := s.StartManual(key)
	switch status {
	case "started":
		return e.JSON(http.StatusAccepted, map[string]string{"status": "started"})
	case "running":
		return e.JSON(http.StatusConflict, map[string]string{"status": "running"})
	default:
		return e.JSON(http.StatusTooManyRequests, map[string]any{
			"status":            "cooldown",
			"retryAfterSeconds": int(wait.Round(time.Second) / time.Second),
		})
	}
}

func (s *Service) setMatch(e *core.RequestEvent) error {
	var body matchRequest
	if err := e.BindBody(&body); err != nil {
		return e.BadRequestError("invalid match body", err)
	}
	switch body.MatchStatus {
	case MatchManual, MatchConfirmed, MatchRejected:
	default:
		return e.BadRequestError("matchStatus must be manual, confirmed, or rejected", nil)
	}
	if body.MatchStatus != MatchRejected {
		if body.TmdbMediaType != "tv" && body.TmdbMediaType != "movie" {
			return e.BadRequestError("tmdbMediaType must be tv or movie", nil)
		}
		if body.TmdbID <= 0 {
			return e.BadRequestError("tmdbId is required", nil)
		}
	}
	rec, err := e.App.FindRecordById(colEntries, e.Request.PathValue("id"))
	if err != nil {
		return e.NotFoundError("season entry not found", err)
	}
	if body.TmdbMediaType != "" {
		rec.Set("tmdbMediaType", body.TmdbMediaType)
	}
	rec.Set("tmdbId", body.TmdbID)
	rec.Set("tmdbSeasonNumber", body.TmdbSeasonNumber)
	rec.Set("matchStatus", body.MatchStatus)
	rec.Set("matchOrigin", OriginUser)
	if body.MatchStatus == MatchRejected {
		rec.Set("confidence", 0)
	} else {
		rec.Set("confidence", 1)
	}
	rec.Set("matchedAt", types.NowDateTime())
	if err := e.App.Save(rec); err != nil {
		return err
	}
	if body.MatchStatus == MatchManual || body.MatchStatus == MatchConfirmed {
		seasonKey := ""
		title := rec.GetString("titleCn")
		if season, err := e.App.FindRecordById(colSeasons, rec.GetString("season")); err == nil {
			seasonKey = season.GetString("key")
		}
		if err := s.upsertMemory(rec.GetInt("bgmId"), rec.GetString("tmdbMediaType"), rec.GetInt("tmdbId"), rec.GetInt("tmdbSeasonNumber"), body.MatchStatus, seasonKey, title); err != nil {
			e.App.Logger().Warn("match memory save failed", "error", err)
		}
	}
	return e.JSON(http.StatusOK, map[string]any{
		"id":               rec.Id,
		"tmdbMediaType":    rec.GetString("tmdbMediaType"),
		"tmdbId":           rec.GetInt("tmdbId"),
		"tmdbSeasonNumber": rec.GetInt("tmdbSeasonNumber"),
		"matchStatus":      rec.GetString("matchStatus"),
		"matchOrigin":      rec.GetString("matchOrigin"),
	})
}
