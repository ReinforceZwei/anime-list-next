package bangumi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEmbeddedHasMappings(t *testing.T) {
	s := NewStore()
	if s.Len() < 8000 {
		t.Fatalf("embedded snapshot has %d items; regenerate server/bangumi/snapshot.json", s.Len())
	}
	got, ok := s.Lookup(806)
	if !ok || got.TmdbID != 10826 || got.TmdbMediaType != "tv" || got.SeasonExplicit {
		t.Fatalf("bgm 806: ok=%v %+v", ok, got)
	}
	meta := s.Meta()
	if meta.Commit != "111b53de5a5848552bb87ee8cd3f5229317e5fd4" {
		t.Fatalf("commit pin: %s", meta.Commit)
	}
	if meta.License != License {
		t.Fatalf("license: %s", meta.License)
	}
}

func TestRefreshKeepsLastGoodOnFailure(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusBadGateway)
	}))
	defer upstream.Close()

	s := NewStore()
	before := s.Len()
	dir := t.TempDir()
	path := filepath.Join(dir, "bangumi-tmdb.json")
	s.userAgent = "test"
	s.refresh(discardLog{}, path, upstream.URL, upstream.URL)
	if s.Len() != before {
		t.Fatalf("len changed %d → %d", before, s.Len())
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("failure wrote a snapshot: %v", err)
	}
}

func TestRefreshReplacesAndWritesFile(t *testing.T) {
	const payload = `{"items":[{"title":"New","begin":"2024-01-02","sites":[{"site":"bangumi","id":"55"},{"site":"tmdb","id":"tv/9/season/4"}]}]}`
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "test-agent" {
			http.Error(w, "ua", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(payload))
	}))
	defer upstream.Close()

	s := NewStore()
	s.userAgent = "test-agent"
	dir := t.TempDir()
	path := filepath.Join(dir, "bangumi-tmdb.json")
	s.refresh(discardLog{}, path, upstream.URL, "")
	got, ok := s.Lookup(55)
	if !ok || got.TmdbID != 9 || got.TmdbSeasonNumber != 4 || !got.SeasonExplicit {
		t.Fatalf("refreshed entry: ok=%v %+v", ok, got)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	again := NewStore()
	if err := again.LoadFile(path); err != nil {
		t.Fatal(err)
	}
	if _, ok := again.Lookup(55); !ok {
		t.Fatal("reloaded file missing mapping")
	}
	if again.Len() != 1 {
		t.Fatalf("file should replace embedded map, len=%d", again.Len())
	}
}

func TestRememberDoesNotOverrideExplicit(t *testing.T) {
	s := NewStore()
	s.mu.Lock()
	s.byID[1] = Entry{TmdbID: 2, TmdbMediaType: "tv", TmdbSeasonNumber: 3, SeasonExplicit: true}
	s.byID[2] = Entry{TmdbID: 4, TmdbMediaType: "tv", TmdbSeasonNumber: 1, SeasonExplicit: false}
	s.mu.Unlock()
	s.Remember(1, 9)
	s.Remember(2, 6)
	explicit, _ := s.Lookup(1)
	inferred, _ := s.Lookup(2)
	if explicit.TmdbSeasonNumber != 3 {
		t.Fatalf("explicit overwritten: %+v", explicit)
	}
	if !inferred.SeasonExplicit || inferred.TmdbSeasonNumber != 6 {
		t.Fatalf("inferred not remembered: %+v", inferred)
	}
}

type discardLog struct{}

func (discardLog) Warn(string, ...any) {}
func (discardLog) Info(string, ...any) {}
