package seasons

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"

	"github.com/ReinforceZwei/anime-list-next/server/seasons/source"
)

type runCounts struct {
	Main             int `json:"main"`
	Footer           int `json:"footer"`
	Added            int `json:"added"`
	Updated          int `json:"updated"`
	Missing          int `json:"missing"`
	Unchanged        int `json:"unchanged"`
	EnrichmentOK     int `json:"enrichmentOk"`
	EnrichmentFailed int `json:"enrichmentFailed"`
	Matched          int `json:"matched"`
	NeedsReview      int `json:"needsReview"`
}

type renamedChange struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Reason string `json:"reason"`
}

type runChanges struct {
	Added   []string        `json:"added,omitempty"`
	Updated []string        `json:"updated,omitempty"`
	Missing []string        `json:"missing,omitempty"`
	Renamed []renamedChange `json:"renamed,omitempty"`
}

type syncOutcome struct {
	SeasonKey  string
	Trigger    string
	Started    time.Time
	Outcome    string
	HTTPStatus int
	Error      string
	Counts     runCounts
	Changes    runChanges
}

func (s *Service) syncSeason(ctx context.Context, key, trigger string) {
	outcome := &syncOutcome{SeasonKey: key, Trigger: trigger, Started: time.Now()}
	defer s.finishRun(outcome)

	s.App.Logger().Info("season sync started", "season", key, "trigger", trigger)
	season, err := s.ensureSeason(key)
	if err != nil {
		outcome.fail(err)
		return
	}
	page, err := s.Adapter.Fetch(ctx, key, season.GetString("etag"), season.GetString("lastModified"))
	if err != nil {
		outcome.fail(err)
		s.markSeasonFailed(season, err.Error())
		return
	}
	outcome.HTTPStatus = page.StatusCode
	if page.NotPublished {
		s.markNotPublished(season, outcome)
		return
	}
	if page.NotModified {
		s.touchChecked(season)
		outcome.Outcome = "unchanged"
		s.sideData(ctx, season, outcome)
		return
	}

	snap, err := s.Adapter.Parse(page.Body)
	if err != nil {
		outcome.fail(err)
		s.markSeasonFailed(season, err.Error())
		return
	}
	if err := Validate(key, snap, season.GetInt("mainCount")); err != nil {
		outcome.fail(err)
		s.markSeasonFailed(season, err.Error())
		return
	}
	hash := ContentHash(snap)
	if hash != "" && hash == season.GetString("contentHash") {
		season.Set("etag", page.ETag)
		season.Set("lastModified", page.LastModified)
		if err := s.touchChecked(season); err != nil {
			outcome.fail(err)
			return
		}
		outcome.Outcome = "unchanged"
		s.sideData(ctx, season, outcome)
		return
	}
	if err := s.applyLineup(ctx, season, snap, page, hash, outcome); err != nil {
		outcome.fail(err)
		s.markSeasonFailed(season, err.Error())
		return
	}
	outcome.Outcome = "updated"
	s.sideData(ctx, season, outcome)
}

func (s *Service) applyLineup(ctx context.Context, season *core.Record, snap source.Snapshot, page source.Page, hash string, outcome *syncOutcome) error {
	existing, err := s.entries(season.Id)
	if err != nil {
		return err
	}
	keys := EntryKeys(snap.Entries)
	incoming := make([]Incoming, len(snap.Entries))
	for i, entry := range snap.Entries {
		incoming[i] = Incoming{
			Index: i, Key: keys[i], CoverURL: entry.CoverURL, OfficialURL: OfficialURL(entry),
		}
	}
	stored := make([]Stored, len(existing))
	byKey := map[string]*core.Record{}
	for i, rec := range existing {
		stored[i] = Stored{
			Key: rec.GetString("entryKey"), CoverURL: rec.GetString("coverSourceUrl"),
			OfficialURL: officialFromRecord(rec), BgmID: rec.GetInt("bgmId"),
		}
		byKey[stored[i].Key] = rec
	}
	keyMatches, restIn, restSt := PairByEntryKey(incoming, stored)
	knownSubjects := map[int]Subject{}
	if len(restIn) > 0 && len(restSt) > 0 && s.Bangumi != nil {
		seasonStart := seasonStartOf(snap.SeasonKey)
		for i := range restIn {
			if err := ctx.Err(); err != nil {
				return err
			}
			entry := snap.Entries[restIn[i].Index]
			subj, err := s.Bangumi.Find(ctx, entry.TitleJP, entry.TitleCN, seasonStart)
			if err != nil {
				if !errors.Is(err, ErrNoSubject) {
					s.App.Logger().Warn("bangumi rename lookup failed", "season", snap.SeasonKey, "title", entry.TitleJP, "error", err)
				}
			} else {
				restIn[i].BgmID = subj.ID
				knownSubjects[restIn[i].Index] = subj
			}
			if err := s.pause(ctx, 350*time.Millisecond); err != nil {
				return err
			}
		}
	}
	restMatches, missingKeys := PairRemainder(restIn, restSt)
	matches := append(keyMatches, restMatches...)

	return s.App.RunInTransaction(func(tx core.App) error {
		for _, match := range matches {
			if match.StoredKey == "" {
				continue
			}
			rec := byKey[match.StoredKey]
			if rec == nil {
				continue
			}
			if rec.GetString("entryKey") != keys[match.IncomingIndex] {
				rec.Set("entryKey", "tmp~"+rec.Id)
				if err := tx.Save(rec); err != nil {
					return err
				}
			}
		}
		for _, match := range matches {
			entry := snap.Entries[match.IncomingIndex]
			key := keys[match.IncomingIndex]
			if match.StoredKey == "" {
				col, err := tx.FindCollectionByNameOrId(colEntries)
				if err != nil {
					return err
				}
				rec := core.NewRecord(col)
				rec.Set("season", season.Id)
				applySource(rec, entry, key)
				rec.Set("state", "active")
				rec.Set("changeKind", "new")
				rec.Set("enrichmentStatus", "pending")
				rec.Set("matchStatus", MatchNone)
				if subj, ok := knownSubjects[match.IncomingIndex]; ok {
					applySubject(rec, subj)
				}
				if err := tx.Save(rec); err != nil {
					return err
				}
				push(&outcome.Changes.Added, entry.TitleCN)
				outcome.Counts.Added++
				continue
			}
			rec := byKey[match.StoredKey]
			wasMissing := rec.GetString("state") == "missing"
			changed := sourceChanged(rec, entry) || rec.GetString("entryKey") != key
			applySource(rec, entry, key)
			rec.Set("state", "active")
			rec.Set("missingSince", nil)
			switch {
			case changed || wasMissing:
				rec.Set("changeKind", "changed")
				push(&outcome.Changes.Updated, entry.TitleCN)
				outcome.Counts.Updated++
				if match.Reason != "entryKey" && match.Reason != "new" {
					outcome.Changes.Renamed = append(outcome.Changes.Renamed, renamedChange{
						From: match.StoredKey, To: key, Reason: match.Reason,
					})
				}
			default:
				rec.Set("changeKind", "")
				outcome.Counts.Unchanged++
			}
			if err := tx.Save(rec); err != nil {
				return err
			}
		}
		now := types.NowDateTime()
		for _, key := range missingKeys {
			rec := byKey[key]
			if rec == nil || rec.GetString("state") == "missing" {
				continue
			}
			rec.Set("state", "missing")
			rec.Set("missingSince", now)
			rec.Set("changeKind", "missing")
			if err := tx.Save(rec); err != nil {
				return err
			}
			push(&outcome.Changes.Missing, rec.GetString("titleCn"))
			outcome.Counts.Missing++
		}
		main, footer := 0, 0
		for _, entry := range snap.Entries {
			if entry.Group == source.GroupFooter {
				footer++
			} else {
				main++
			}
		}
		outcome.Counts.Main = main
		outcome.Counts.Footer = footer
		if snap.Label != "" {
			season.Set("label", snap.Label)
		}
		season.Set("source", s.Adapter.ID())
		if snap.SourceURL != "" {
			season.Set("sourceUrl", snap.SourceURL)
		}
		season.Set("declaredCount", snap.DeclaredCount)
		if snap.CategoryCounts == nil {
			snap.CategoryCounts = map[string]int{}
		}
		season.Set("categoryCounts", snap.CategoryCounts)
		season.Set("mainCount", main)
		season.Set("footerCount", footer)
		season.Set("contentHash", hash)
		season.Set("etag", page.ETag)
		season.Set("lastModified", page.LastModified)
		season.Set("status", "ok")
		season.Set("failureCount", 0)
		season.Set("lastError", "")
		now = types.NowDateTime()
		season.Set("lastCheckedAt", now)
		season.Set("lastChangedAt", now)
		return tx.Save(season)
	})
}

func (s *Service) sideData(ctx context.Context, season *core.Record, outcome *syncOutcome) {
	entries, err := s.entries(season.Id)
	if err != nil {
		s.App.Logger().Error("season entries reload failed", "season", season.GetString("key"), "error", err)
		return
	}
	if !s.SkipCovers {
		s.cacheCovers(ctx, entries)
	}
	s.enrichEntries(ctx, season, entries, outcome)
	s.applyRememberedMatches(season, entries)
	s.matchEntries(ctx, season, entries, outcome)
	s.writeNeedsReview(season, outcome)
}

func (s *Service) cacheCovers(ctx context.Context, entries []*core.Record) {
	for _, rec := range entries {
		if err := ctx.Err(); err != nil {
			return
		}
		if rec.GetString("state") == "missing" {
			continue
		}
		raw := rec.GetString("coverSourceUrl")
		if raw == "" || rec.GetString("cover") != "" {
			continue
		}
		data, name, err := s.downloadCover(ctx, raw)
		if err != nil {
			s.App.Logger().Warn("cover download failed", "entry", rec.GetString("marker"), "error", err)
			continue
		}
		file, err := filesystem.NewFileFromBytes(data, name)
		if err != nil {
			s.App.Logger().Warn("cover file failed", "entry", rec.GetString("marker"), "error", err)
			continue
		}
		rec.Set("cover", file)
		rec.Set("coverHash", sha256Hex(data))
		if err := s.App.Save(rec); err != nil {
			s.App.Logger().Warn("cover save failed", "entry", rec.GetString("marker"), "error", err)
		}
		if err := s.pause(ctx, 400*time.Millisecond); err != nil {
			return
		}
	}
}

func (s *Service) downloadCover(ctx context.Context, raw string) ([]byte, string, error) {
	parsed, err := safeURL(raw)
	if err != nil {
		return nil, "", err
	}
	resp, err := source.DoRetry(ctx, s.HTTP, func() (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", source.UserAgent)
		req.Header.Set("Accept", "image/avif,image/webp,image/*,*/*")
		if s.Adapter != nil {
			for key, values := range s.Adapter.CoverHeaders(raw) {
				for _, value := range values {
					req.Header.Add(key, value)
				}
			}
		}
		return req, nil
	}, s.sleeper())
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("cover http %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, "", err
	}
	kind := http.DetectContentType(data)
	switch {
	case strings.Contains(kind, "png"):
		return data, "cover.png", nil
	case strings.Contains(kind, "webp"):
		return data, "cover.webp", nil
	case strings.Contains(kind, "gif"):
		return data, "cover.gif", nil
	case strings.Contains(kind, "jpeg"), strings.Contains(kind, "jpg"):
		return data, "cover.jpg", nil
	default:
		return nil, "", fmt.Errorf("cover is %s, not an image", kind)
	}
}

func (s *Service) enrichEntries(ctx context.Context, season *core.Record, entries []*core.Record, outcome *syncOutcome) {
	if s.Bangumi == nil {
		return
	}
	start := seasonStartOf(season.GetString("key"))
	for _, rec := range entries {
		if err := ctx.Err(); err != nil {
			return
		}
		if rec.GetString("state") == "missing" || !needsEnrich(rec) {
			continue
		}
		subj, err := s.Bangumi.Find(ctx, rec.GetString("titleJp"), rec.GetString("titleCn"), start)
		switch {
		case err == nil:
			applySubject(rec, subj)
			outcome.Counts.EnrichmentOK++
		case errors.Is(err, ErrNoSubject):
			rec.Set("enrichmentStatus", "nomatch")
			rec.Set("enrichedAt", types.NowDateTime())
		default:
			rec.Set("enrichmentStatus", "failed")
			rec.Set("enrichedAt", types.NowDateTime())
			outcome.Counts.EnrichmentFailed++
			s.App.Logger().Warn("bangumi enrichment failed", "entry", rec.GetString("marker"), "error", err)
		}
		s.backfillMemory(season, rec)
		if err := s.App.Save(rec); err != nil {
			s.App.Logger().Warn("enrichment save failed", "entry", rec.GetString("marker"), "error", err)
		}
		if err := s.pause(ctx, 350*time.Millisecond); err != nil {
			return
		}
	}
}

func (s *Service) applyRememberedMatches(season *core.Record, entries []*core.Record) {
	for _, rec := range entries {
		if rec.GetInt("bgmId") <= 0 || !MemoryApplies(rec.GetString("matchStatus")) {
			s.backfillMemory(season, rec)
			continue
		}
		mem, err := s.App.FindFirstRecordByFilter(colMemory, "bgmId = {:id}", dbx.Params{"id": rec.GetInt("bgmId")})
		if err != nil {
			s.backfillMemory(season, rec)
			continue
		}
		rec.Set("tmdbMediaType", mem.GetString("tmdbMediaType"))
		rec.Set("tmdbId", mem.GetInt("tmdbId"))
		rec.Set("tmdbSeasonNumber", mem.GetInt("tmdbSeasonNumber"))
		rec.Set("matchStatus", MatchManual)
		rec.Set("matchOrigin", OriginMemory)
		rec.Set("confidence", 1)
		rec.Set("matchedAt", types.NowDateTime())
		if err := s.App.Save(rec); err != nil {
			s.App.Logger().Warn("remembered match save failed", "entry", rec.GetString("marker"), "error", err)
		}
	}
}

func (s *Service) backfillMemory(season *core.Record, rec *core.Record) {
	if rec.GetInt("bgmId") <= 0 || rec.GetString("matchOrigin") != OriginUser {
		return
	}
	status := rec.GetString("matchStatus")
	if status != MatchManual && status != MatchConfirmed {
		return
	}
	if err := s.upsertMemory(rec.GetInt("bgmId"), rec.GetString("tmdbMediaType"), rec.GetInt("tmdbId"), rec.GetInt("tmdbSeasonNumber"), status, season.GetString("key"), rec.GetString("titleCn")); err != nil {
		s.App.Logger().Warn("match memory save failed", "bgmId", rec.GetInt("bgmId"), "error", err)
	}
}

func (s *Service) matchEntries(ctx context.Context, season *core.Record, entries []*core.Record, outcome *syncOutcome) {
	if s.Matcher == nil || s.Matcher.Client == nil {
		return
	}
	start := seasonStartOf(season.GetString("key"))
	for _, rec := range entries {
		if err := ctx.Err(); err != nil {
			return
		}
		if !needsMatch(rec) {
			continue
		}
		fresh, err := s.App.FindRecordById(colEntries, rec.Id)
		if err != nil {
			continue
		}
		if ProtectedMatch(fresh.GetString("matchStatus")) || fresh.GetString("matchOrigin") == OriginMemory {
			continue
		}
		result, err := s.Matcher.Match(ctx, fresh.GetString("titleJp"), fresh.GetString("titleCn"), start)
		if err != nil {
			s.App.Logger().Warn("tmdb match failed", "entry", fresh.GetString("marker"), "error", err)
			continue
		}
		if result.Candidates == nil {
			result.Candidates = []Candidate{}
		}
		fresh.Set("candidates", result.Candidates)
		fresh.Set("matchedAt", types.NowDateTime())
		if result.Status == MatchAuto && result.ID > 0 {
			fresh.Set("matchStatus", MatchAuto)
			fresh.Set("matchOrigin", OriginAuto)
			fresh.Set("tmdbMediaType", result.MediaType)
			fresh.Set("tmdbId", result.ID)
			fresh.Set("tmdbSeasonNumber", result.SeasonNumber)
			fresh.Set("confidence", result.Confidence)
			outcome.Counts.Matched++
		} else {
			fresh.Set("matchStatus", MatchNone)
		}
		if err := s.App.Save(fresh); err != nil {
			s.App.Logger().Warn("tmdb match save failed", "entry", fresh.GetString("marker"), "error", err)
		}
		if err := s.pause(ctx, 300*time.Millisecond); err != nil {
			return
		}
	}
}

func (s *Service) writeNeedsReview(season *core.Record, outcome *syncOutcome) {
	entries, err := s.entries(season.Id)
	if err != nil {
		return
	}
	n := 0
	for _, rec := range entries {
		if rec.GetString("group") != source.GroupMain || rec.GetString("state") == "missing" {
			continue
		}
		switch rec.GetString("matchStatus") {
		case "", MatchNone, MatchRejected:
			n++
		}
	}
	outcome.Counts.NeedsReview = n
	season.Set("needsReviewCount", n)
	if err := s.App.Save(season); err != nil {
		s.App.Logger().Warn("needs-review save failed", "season", season.GetString("key"), "error", err)
	}
}

func (s *Service) upsertMemory(bgmID int, media string, tmdbID, seasonNumber int, status, seasonKey, title string) error {
	if bgmID <= 0 || (status != MatchManual && status != MatchConfirmed) {
		return nil
	}
	rec, err := s.App.FindFirstRecordByFilter(colMemory, "bgmId = {:id}", dbx.Params{"id": bgmID})
	if err != nil {
		col, findErr := s.App.FindCollectionByNameOrId(colMemory)
		if findErr != nil {
			return findErr
		}
		rec = core.NewRecord(col)
		rec.Set("bgmId", bgmID)
	}
	rec.Set("tmdbMediaType", media)
	rec.Set("tmdbId", tmdbID)
	rec.Set("tmdbSeasonNumber", seasonNumber)
	rec.Set("matchStatus", status)
	rec.Set("seasonKey", seasonKey)
	rec.Set("titleCn", title)
	return s.App.Save(rec)
}

func (s *Service) ensureSeason(key string) (*core.Record, error) {
	rec, err := s.App.FindFirstRecordByFilter(colSeasons, "key = {:key}", dbx.Params{"key": key})
	if err == nil {
		return rec, nil
	}
	col, err := s.App.FindCollectionByNameOrId(colSeasons)
	if err != nil {
		return nil, err
	}
	rec = core.NewRecord(col)
	rec.Set("key", key)
	if season, ok := ParseSeasonKey(key); ok {
		rec.Set("label", season.Label())
	}
	rec.Set("source", "yucwiki")
	rec.Set("sourceUrl", "https://yuc.wiki/"+key+"/")
	rec.Set("status", "not_published")
	if err := s.App.Save(rec); err != nil {
		return nil, err
	}
	return rec, nil
}

func (s *Service) entries(seasonID string) ([]*core.Record, error) {
	return s.App.FindRecordsByFilter(colEntries, "season = {:season}", "order", 0, 0, dbx.Params{"season": seasonID})
}

func (s *Service) markSeasonFailed(season *core.Record, message string) {
	season.Set("status", "failed")
	season.Set("failureCount", season.GetInt("failureCount")+1)
	season.Set("lastError", clip(message, 2000))
	season.Set("lastCheckedAt", types.NowDateTime())
	if err := s.App.Save(season); err != nil {
		s.App.Logger().Error("season failure save failed", "season", season.GetString("key"), "error", err)
	}
}

func (s *Service) markNotPublished(season *core.Record, outcome *syncOutcome) {
	season.Set("lastCheckedAt", types.NowDateTime())
	if season.GetString("contentHash") == "" {
		season.Set("status", "not_published")
		season.Set("lastError", "")
		outcome.Outcome = "not_published"
	} else {
		season.Set("status", "failed")
		season.Set("failureCount", season.GetInt("failureCount")+1)
		season.Set("lastError", "source returned 404")
		outcome.Outcome = "failed"
		outcome.Error = "source returned 404"
	}
	if err := s.App.Save(season); err != nil {
		outcome.fail(err)
	}
}

func (s *Service) touchChecked(season *core.Record) error {
	season.Set("lastCheckedAt", types.NowDateTime())
	if season.GetString("contentHash") != "" {
		season.Set("status", "ok")
		season.Set("lastError", "")
		season.Set("failureCount", 0)
	}
	return s.App.Save(season)
}

func (s *Service) finishRun(outcome *syncOutcome) {
	if outcome.Outcome == "" {
		outcome.Outcome = "failed"
	}
	s.App.Logger().Info("season sync finished",
		"season", outcome.SeasonKey,
		"trigger", outcome.Trigger,
		"outcome", outcome.Outcome,
		"added", outcome.Counts.Added,
		"updated", outcome.Counts.Updated,
		"missing", outcome.Counts.Missing,
		"error", outcome.Error,
	)
	col, err := s.App.FindCollectionByNameOrId(colRuns)
	if err != nil {
		s.App.Logger().Error("seasonRuns collection missing", "error", err)
		return
	}
	rec := core.NewRecord(col)
	rec.Set("seasonKey", outcome.SeasonKey)
	rec.Set("trigger", outcome.Trigger)
	rec.Set("outcome", outcome.Outcome)
	rec.Set("startedAt", outcome.Started)
	rec.Set("finishedAt", types.NowDateTime())
	rec.Set("httpStatus", outcome.HTTPStatus)
	rec.Set("error", clip(outcome.Error, 2000))
	rec.Set("counts", outcome.Counts)
	rec.Set("changes", outcome.Changes)
	if err := s.App.Save(rec); err != nil {
		s.App.Logger().Error("season run save failed", "error", err)
		return
	}
	runs, err := s.App.FindRecordsByFilter(colRuns, "id != ''", "-startedAt", 0, 0)
	if err != nil {
		return
	}
	for _, old := range runs[min(keepRuns, len(runs)):] {
		if err := s.App.Delete(old); err != nil {
			s.App.Logger().Warn("season run prune failed", "error", err)
			return
		}
	}
}

func (o *syncOutcome) fail(err error) {
	o.Outcome = "failed"
	if err != nil {
		o.Error = err.Error()
	}
}

func applySource(rec *core.Record, entry source.Entry, key string) {
	rec.Set("entryKey", key)
	rec.Set("marker", entry.Marker)
	rec.Set("order", entry.Order)
	rec.Set("group", entry.Group)
	rec.Set("category", entry.Category)
	rec.Set("tags", entry.Tags)
	rec.Set("footerKind", entry.FooterKind)
	rec.Set("titleCn", entry.TitleCN)
	rec.Set("titleJp", entry.TitleJP)
	rec.Set("broadcast", entry.Broadcast)
	rec.Set("broadcastExtra", entry.BroadcastExtra)
	rec.Set("staff", entry.Staff)
	rec.Set("cast", entry.Cast)
	links := entry.Links
	if links == nil {
		links = []source.Link{}
	}
	rec.Set("links", links)
	if rec.GetString("coverSourceUrl") != entry.CoverURL {
		rec.Set("cover", "")
		rec.Set("coverHash", "")
	}
	rec.Set("coverSourceUrl", entry.CoverURL)
}

func applySubject(rec *core.Record, subj Subject) {
	rec.Set("bgmId", subj.ID)
	rec.Set("bgmNameCn", subj.NameCN)
	rec.Set("synopsis", subj.Summary)
	rec.Set("enrichmentStatus", "ok")
	rec.Set("enrichedAt", types.NowDateTime())
}

func sourceChanged(rec *core.Record, entry source.Entry) bool {
	if rec.GetString("titleCn") != entry.TitleCN || rec.GetString("titleJp") != entry.TitleJP {
		return true
	}
	if rec.GetString("category") != entry.Category || rec.GetString("tags") != entry.Tags || rec.GetString("footerKind") != entry.FooterKind {
		return true
	}
	if rec.GetString("broadcast") != entry.Broadcast || rec.GetString("broadcastExtra") != entry.BroadcastExtra {
		return true
	}
	if rec.GetString("staff") != entry.Staff || rec.GetString("cast") != entry.Cast {
		return true
	}
	if rec.GetString("coverSourceUrl") != entry.CoverURL || rec.GetString("marker") != entry.Marker || rec.GetString("group") != entry.Group {
		return true
	}
	if rec.GetInt("order") != entry.Order {
		return true
	}
	var stored []source.Link
	_ = rec.UnmarshalJSONField("links", &stored)
	return linksKey(stored) != linksKey(entry.Links)
}

func linksKey(links []source.Link) string {
	var b strings.Builder
	for _, link := range links {
		b.WriteString(link.Label)
		b.WriteByte(0)
		b.WriteString(link.URL)
		b.WriteByte(1)
	}
	return b.String()
}

func officialFromRecord(rec *core.Record) string {
	var links []source.Link
	_ = rec.UnmarshalJSONField("links", &links)
	return OfficialURL(source.Entry{Links: links})
}

func needsEnrich(rec *core.Record) bool {
	switch rec.GetString("enrichmentStatus") {
	case "", "pending", "failed":
		return true
	case "nomatch":
		at := rec.GetDateTime("enrichedAt")
		return at.IsZero() || time.Since(at.Time()) > 7*24*time.Hour
	default:
		return false
	}
}

func needsMatch(rec *core.Record) bool {
	if rec.GetString("state") == "missing" || ProtectedMatch(rec.GetString("matchStatus")) {
		return false
	}
	if rec.GetString("matchStatus") == MatchAuto || rec.GetString("matchOrigin") == OriginMemory {
		return false
	}
	at := rec.GetDateTime("matchedAt")
	if !at.IsZero() && time.Since(at.Time()) < 20*time.Hour {
		return false
	}
	return true
}

func seasonStartOf(key string) time.Time {
	season, ok := ParseSeasonKey(key)
	if !ok {
		return time.Time{}
	}
	return season.Start(HongKong)
}

func (s *Service) pause(ctx context.Context, d time.Duration) error {
	if s.NoDelay {
		return ctx.Err()
	}
	sleep := s.sleeper()
	return sleep(ctx, d)
}

func (s *Service) sleeper() source.Sleeper {
	if s.NoDelay {
		return func(context.Context, time.Duration) error { return nil }
	}
	return source.DefaultSleep
}

func push(list *[]string, value string) {
	if value == "" || len(*list) >= 40 {
		return
	}
	*list = append(*list, value)
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func safeURL(raw string) (*url.URL, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if err := rejectURL(parsed); err != nil {
		return nil, err
	}
	return parsed, nil
}

func rejectURL(parsed *url.URL) error {
	if parsed == nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return errors.New("unsupported cover url")
	}
	host := parsed.Hostname()
	if strings.EqualFold(host, "localhost") {
		return errors.New("refusing localhost")
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() {
			return errors.New("refusing private address")
		}
	}
	return nil
}

func newHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			return rejectURL(req.URL)
		},
	}
}
