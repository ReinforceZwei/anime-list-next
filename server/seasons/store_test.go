package seasons

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	_ "github.com/ReinforceZwei/anime-list-next/server/migrations"
	"github.com/ReinforceZwei/anime-list-next/server/seasons/source"
	"github.com/ReinforceZwei/anime-list-next/server/seasons/source/yucwiki"
)

type scriptPage struct {
	body         []byte
	etag         string
	notModified  bool
	notPublished bool
	dropMarker   string
}

type scriptedAdapter struct {
	pages map[string]*scriptPage
}

func (a *scriptedAdapter) ID() string { return "yucwiki" }
func (a *scriptedAdapter) SeasonURL(key string) string {
	return "https://yuc.wiki/" + key + "/"
}
func (a *scriptedAdapter) CoverHeaders(string) http.Header { return nil }

func (a *scriptedAdapter) Fetch(_ context.Context, key, etag, lastModified string) (source.Page, error) {
	page := a.pages[key]
	if page == nil || page.notPublished {
		return source.Page{NotPublished: true, StatusCode: 404}, nil
	}
	if etag != "" && page.notModified {
		return source.Page{NotModified: true, ETag: etag, LastModified: lastModified, StatusCode: 304}, nil
	}
	return source.Page{ETag: page.etag, Body: page.body, StatusCode: 200}, nil
}

func (a *scriptedAdapter) Parse(body []byte) (source.Snapshot, error) {
	snap, err := yucwiki.Parse(body)
	if err != nil {
		return snap, err
	}
	for _, page := range a.pages {
		if page.dropMarker == "" || !bytes.Equal(page.body, body) {
			continue
		}
		kept := snap.Entries[:0]
		var dropped source.Entry
		for _, entry := range snap.Entries {
			if entry.Marker == page.dropMarker {
				dropped = entry
				continue
			}
			kept = append(kept, entry)
		}
		snap.Entries = append([]source.Entry(nil), kept...)
		if dropped.Group == source.GroupMain {
			snap.DeclaredCount--
			if snap.CategoryCounts != nil && snap.CategoryCounts[dropped.Category] > 0 {
				snap.CategoryCounts[dropped.Category]--
			}
		}
	}
	return snap, nil
}

func testService(t *testing.T, adapter source.Adapter) (*tests.TestApp, *Service) {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	svc := &Service{App: app, Adapter: adapter, NoDelay: true, SkipCovers: true}
	return app, svc
}

func winterBody(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("source", "yucwiki", "testdata", "202701.html"))
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestSyncWinterFixture(t *testing.T) {
	body := winterBody(t)
	page := &scriptPage{body: body, etag: "v1"}
	adapter := &scriptedAdapter{pages: map[string]*scriptPage{"202701": page}}
	app, svc := testService(t, adapter)

	svc.syncSeason(context.Background(), "202701", "manual")

	season := mustSeason(t, app, "202701")
	if season.GetString("status") != "ok" {
		t.Fatalf("status %s error %s", season.GetString("status"), season.GetString("lastError"))
	}
	if season.GetInt("mainCount") != 63 || season.GetInt("footerCount") != 11 {
		t.Fatalf("counts main %d footer %d", season.GetInt("mainCount"), season.GetInt("footerCount"))
	}
	if season.GetString("etag") != "v1" || season.GetString("contentHash") == "" {
		t.Fatalf("etag %q hash %q", season.GetString("etag"), season.GetString("contentHash"))
	}
	entries := mustEntries(t, app, season.Id)
	if len(entries) != 74 {
		t.Fatalf("entries %d", len(entries))
	}
	first := findMarker(entries, "A03")
	if first.GetString("titleCn") != "阿卡纳迪亚" || first.GetString("state") != "active" {
		t.Fatalf("A03 %q state %s", first.GetString("titleCn"), first.GetString("state"))
	}
	if first.GetString("changeKind") != "new" || first.GetString("matchStatus") != MatchNone {
		t.Fatalf("change %s match %s", first.GetString("changeKind"), first.GetString("matchStatus"))
	}
	if outcomes := runOutcomes(mustRuns(t, app, "202701")); len(outcomes) != 1 || outcomes[0] != "updated" {
		t.Fatalf("runs %#v", outcomes)
	}

	page.notModified = true
	svc.syncSeason(context.Background(), "202701", "cron")
	season = mustSeason(t, app, "202701")
	if season.GetString("status") != "ok" {
		t.Fatalf("second status %s %s", season.GetString("status"), season.GetString("lastError"))
	}
	if n := len(mustEntries(t, app, season.Id)); n != 74 {
		t.Fatalf("entries after unchanged %d", n)
	}
	if outcomes := runOutcomes(mustRuns(t, app, "202701")); !contains(outcomes, "unchanged") {
		t.Fatalf("runs after unchanged %#v", outcomes)
	}

	page.notModified = false
	page.etag = "v2"
	page.body = replaceOnce(t, body, []byte("アルカナディア"), []byte("アルカナディア改"))
	svc.syncSeason(context.Background(), "202701", "manual")
	season = mustSeason(t, app, "202701")
	entries = mustEntries(t, app, season.Id)
	if len(entries) != 74 {
		t.Fatalf("entries after rename %d", len(entries))
	}
	renamed := findMarker(entries, "A03")
	if renamed.GetString("titleJp") != "アルカナディア改" {
		t.Fatalf("renamed title %q", renamed.GetString("titleJp"))
	}
	if renamed.Id != first.Id {
		t.Fatalf("rename created a new row %s vs %s", renamed.Id, first.Id)
	}
	if renamed.GetString("changeKind") != "changed" {
		t.Fatalf("change kind %s", renamed.GetString("changeKind"))
	}

	page.dropMarker = "A01"
	page.etag = "v3"
	svc.syncSeason(context.Background(), "202701", "manual")
	season = mustSeason(t, app, "202701")
	if season.GetInt("mainCount") != 62 {
		t.Fatalf("main after drop %d err %s", season.GetInt("mainCount"), season.GetString("lastError"))
	}
	entries = mustEntries(t, app, season.Id)
	if len(entries) != 74 {
		t.Fatalf("soft-delete removed a row, entries %d", len(entries))
	}
	gone := findMarker(entries, "A01")
	if gone.GetString("state") != "missing" || gone.GetString("changeKind") != "missing" {
		t.Fatalf("A01 state %s kind %s", gone.GetString("state"), gone.GetString("changeKind"))
	}

	keptEtag := season.GetString("etag")
	keptHash := season.GetString("contentHash")
	page.dropMarker = ""
	page.body = []byte(`<html><head><title>2027年1月新番表</title><meta name="description" content="共收录 5 部"></head><body><p>共收录 5 部</p></body></html>`)
	page.etag = "bad"
	svc.syncSeason(context.Background(), "202701", "manual")
	season = mustSeason(t, app, "202701")
	if season.GetString("status") != "failed" {
		t.Fatalf("bad page status %s error %s", season.GetString("status"), season.GetString("lastError"))
	}
	if season.GetString("etag") != keptEtag || season.GetString("contentHash") != keptHash {
		t.Fatalf("bad page replaced stored season etag %s hash %s", season.GetString("etag"), season.GetString("contentHash"))
	}
	entries = mustEntries(t, app, season.Id)
	if len(entries) != 74 || findMarker(entries, "A03").GetString("titleJp") != "アルカナディア改" {
		t.Fatal("bad page discarded the last good lineup")
	}

	adapter.pages["202704"] = &scriptPage{notPublished: true}
	svc.syncSeason(context.Background(), "202704", "cron")
	unpublished := mustSeason(t, app, "202704")
	if unpublished.GetString("status") != "not_published" {
		t.Fatalf("unpublished status %s", unpublished.GetString("status"))
	}
	if n := len(mustEntries(t, app, unpublished.Id)); n != 0 {
		t.Fatalf("unpublished entries %d", n)
	}
}

func TestRememberedMatchFollowsBangumiID(t *testing.T) {
	body := winterBody(t)
	adapter := &scriptedAdapter{pages: map[string]*scriptPage{
		"202701": {body: body, etag: "v1"},
	}}
	app, svc := testService(t, adapter)
	svc.syncSeason(context.Background(), "202701", "manual")
	season := mustSeason(t, app, "202701")
	entry := findMarker(mustEntries(t, app, season.Id), "A03")
	entry.Set("bgmId", 4242)
	entry.Set("tmdbMediaType", "tv")
	entry.Set("tmdbId", 999)
	entry.Set("tmdbSeasonNumber", 1)
	entry.Set("matchStatus", MatchManual)
	entry.Set("matchOrigin", OriginUser)
	if err := app.Save(entry); err != nil {
		t.Fatal(err)
	}
	if err := svc.upsertMemory(4242, "tv", 999, 1, MatchManual, "202701", entry.GetString("titleCn")); err != nil {
		t.Fatal(err)
	}

	seasonsCol, err := app.FindCollectionByNameOrId(colSeasons)
	if err != nil {
		t.Fatal(err)
	}
	laterSeason := core.NewRecord(seasonsCol)
	laterSeason.Set("key", "202704")
	laterSeason.Set("status", "ok")
	if err := app.Save(laterSeason); err != nil {
		t.Fatal(err)
	}
	entriesCol, err := app.FindCollectionByNameOrId(colEntries)
	if err != nil {
		t.Fatal(err)
	}
	later := core.NewRecord(entriesCol)
	later.Set("season", laterSeason.Id)
	later.Set("entryKey", "later-arcadia")
	later.Set("titleCn", "阿卡纳迪亚")
	later.Set("group", "main")
	later.Set("state", "active")
	later.Set("bgmId", 4242)
	later.Set("matchStatus", MatchNone)
	later.Set("enrichmentStatus", "pending")
	if err := app.Save(later); err != nil {
		t.Fatal(err)
	}

	svc.applyRememberedMatches(laterSeason, []*core.Record{later})
	reloaded, err := app.FindRecordById(colEntries, later.Id)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.GetInt("tmdbId") != 999 || reloaded.GetInt("tmdbSeasonNumber") != 1 {
		t.Fatalf("remembered tmdb %d season %d", reloaded.GetInt("tmdbId"), reloaded.GetInt("tmdbSeasonNumber"))
	}
	if reloaded.GetString("tmdbMediaType") != "tv" || reloaded.GetString("matchStatus") != MatchManual || reloaded.GetString("matchOrigin") != OriginMemory {
		t.Fatalf("type %s status %s origin %s", reloaded.GetString("tmdbMediaType"), reloaded.GetString("matchStatus"), reloaded.GetString("matchOrigin"))
	}

	original, err := app.FindRecordById(colEntries, entry.Id)
	if err != nil {
		t.Fatal(err)
	}
	svc.applyRememberedMatches(season, []*core.Record{original})
	original, err = app.FindRecordById(colEntries, entry.Id)
	if err != nil {
		t.Fatal(err)
	}
	if original.GetString("matchOrigin") != OriginUser || original.GetInt("tmdbId") != 999 {
		t.Fatalf("existing manual match was overwritten: origin %s id %d", original.GetString("matchOrigin"), original.GetInt("tmdbId"))
	}
}

func mustSeason(t *testing.T, app core.App, key string) *core.Record {
	t.Helper()
	rec, err := app.FindFirstRecordByFilter(colSeasons, "key = {:key}", map[string]any{"key": key})
	if err != nil {
		t.Fatal(err)
	}
	return rec
}

func mustEntries(t *testing.T, app core.App, seasonID string) []*core.Record {
	t.Helper()
	recs, err := app.FindRecordsByFilter(colEntries, "season = {:season}", "order", 0, 0, map[string]any{"season": seasonID})
	if err != nil {
		t.Fatal(err)
	}
	return recs
}

func mustRuns(t *testing.T, app core.App, key string) []*core.Record {
	t.Helper()
	recs, err := app.FindRecordsByFilter(colRuns, "seasonKey = {:key}", "-startedAt", 0, 0, map[string]any{"key": key})
	if err != nil {
		t.Fatal(err)
	}
	return recs
}

func findMarker(entries []*core.Record, marker string) *core.Record {
	for _, rec := range entries {
		if rec.GetString("marker") == marker {
			return rec
		}
	}
	return nil
}

func runOutcomes(recs []*core.Record) []string {
	out := make([]string, len(recs))
	for i, rec := range recs {
		out[i] = rec.GetString("outcome")
	}
	return out
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func replaceOnce(t *testing.T, body, old, new []byte) []byte {
	t.Helper()
	if !bytes.Contains(body, old) {
		t.Fatalf("fixture is missing %q", old)
	}
	return bytes.Replace(body, old, new, 1)
}
