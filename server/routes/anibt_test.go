package routes

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ReinforceZwei/anime-list-next/server/bangumi"
)

func TestNormalizeSeason(t *testing.T) {
	cases := []struct {
		in  string
		out string
		ok  bool
	}{
		{"", "", true},
		{"  2026秋 ", "2026秋", true},
		{"2026-FALL", "2026秋", true},
		{"2026-autumn", "2026秋", true},
		{"2026-SPRING", "2026春", true},
		{"2026-summer", "2026夏", true},
		{"2026-WINTER", "2026冬", true},
		{"2026-FOO", "", false},
		{"fall", "", false},
		{"20261秋", "", false},
	}
	for _, tc := range cases {
		got, ok := NormalizeSeason(tc.in)
		if ok != tc.ok || got != tc.out {
			t.Fatalf("%q → %q %v, want %q %v", tc.in, got, ok, tc.out, tc.ok)
		}
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	if d, ok := ParseRetryAfter("120", now); !ok || d != 120*time.Second {
		t.Fatalf("delta: %v %v", d, ok)
	}
	if d, ok := ParseRetryAfter("0", now); !ok || d != 0 {
		t.Fatalf("zero: %v %v", d, ok)
	}
	if _, ok := ParseRetryAfter("", now); ok {
		t.Fatal("empty should fail")
	}
	header := now.Add(30 * time.Second).Format(http.TimeFormat)
	if d, ok := ParseRetryAfter(header, now); !ok || d != 30*time.Second {
		t.Fatalf("http-date: %v %v", d, ok)
	}
}

func TestBuildUserAgent(t *testing.T) {
	got := BuildUserAgent("1.2.12", "abc")
	want := "ReinforceZwei/anime-list-next/1.2.12 (https://github.com/ReinforceZwei/anime-list-next)"
	if got != want {
		t.Fatalf("version: %s", got)
	}
	got = BuildUserAgent("dev", "abc123")
	if got != "ReinforceZwei/anime-list-next/abc123 (https://github.com/ReinforceZwei/anime-list-next)" {
		t.Fatalf("commit fallback: %s", got)
	}
	got = BuildUserAgent("", "unknown")
	if got != "ReinforceZwei/anime-list-next/dev (https://github.com/ReinforceZwei/anime-list-next)" {
		t.Fatalf("dev fallback: %s", got)
	}
}

func TestEnrichDropsResourceFieldsAndAttachesMapping(t *testing.T) {
	store := bangumi.NewStore()
	raw := []byte(`{"items":{"412008":{"tmdbId":134667,"tmdbSeasonNumber":2,"tmdbMediaType":"tv","seasonExplicit":true,"title":"X","begin":"2026-10-07"}}}`)
	if err := store.LoadSnapshot(raw); err != nil {
		t.Fatal(err)
	}
	routes := &AnibtRoutes{mapping: store}
	premiere := "2026-10-07"
	weekday := 3
	data := &upstreamData{
		CurrentSeason:    "2026秋",
		RequestedSeason:  "2026秋",
		AvailableSeasons: []string{"2026夏", "2026秋"},
		ByWeekday: []upstreamWeekday{{
			Animes: []upstreamAnime{{
				BgmID:        412008,
				Cover:        "https://example.test/cover.jpg",
				Title:        SeasonTitle{Primary: "Primary", Chinese: "中文", Japanese: "日本語"},
				Episodes:     12,
				Rating:       4.8,
				Weekday:      &weekday,
				PremiereDate: &premiere,
				Kind:         "TV",
			}, {
				BgmID: 999,
				Title: SeasonTitle{Primary: "Unmapped"},
			}},
		}},
	}
	resp := routes.enrich(context.Background(), "2026秋", data)
	encoded, err := json.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	text := string(encoded)
	for _, forbidden := range []string{"hasRelease", "rssReleaseCount", "animeId"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("response leaked %s: %s", forbidden, text)
		}
	}
	if resp.Season != "2026秋" || len(resp.Items) != 2 {
		t.Fatalf("shape: %+v", resp)
	}
	mapped := resp.Items[0]
	if mapped.Tmdb == nil || mapped.Tmdb.TmdbID != 134667 || mapped.Tmdb.TmdbSeasonNumber != 2 || mapped.Tmdb.TmdbMediaType != "tv" {
		t.Fatalf("mapping: %+v", mapped.Tmdb)
	}
	if resp.Items[1].Tmdb != nil {
		t.Fatalf("unmapped should be null, got %+v", resp.Items[1].Tmdb)
	}
}

func TestFetchUpstreamStatusAndUserAgent(t *testing.T) {
	const ua = "ReinforceZwei/anime-list-next/test (https://github.com/ReinforceZwei/anime-list-next)"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/seasons/anime" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("User-Agent") != ua {
			http.Error(w, "ua", http.StatusBadRequest)
			return
		}
		if r.URL.Query().Get("season") == "bad" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"ok":false}`)
			return
		}
		if r.URL.Query().Get("season") == "2026冬" {
			w.Header().Set("Retry-After", "15")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = io.WriteString(w, `{"ok":true,"data":{"currentSeason":"2026秋","requestedSeason":"2026秋","availableSeasons":["2026秋"],"byWeekday":[]}}`)
	}))
	defer srv.Close()

	routes := &AnibtRoutes{userAgent: ua, baseURL: srv.URL, client: srv.Client()}
	data, status, _, err := routes.fetchUpstream(context.Background(), "2026秋")
	if err != nil || status != http.StatusOK || data.CurrentSeason != "2026秋" {
		t.Fatalf("ok: status=%d err=%v data=%+v", status, err, data)
	}
	_, status, retry, err := routes.fetchUpstream(context.Background(), "2026冬")
	if status != http.StatusTooManyRequests || retry != "15" || err == nil {
		t.Fatalf("429: status=%d retry=%s err=%v", status, retry, err)
	}
	_, status, _, err = routes.fetchUpstream(context.Background(), "bad")
	if status != http.StatusBadRequest || err == nil {
		t.Fatalf("400: status=%d err=%v", status, err)
	}
}
