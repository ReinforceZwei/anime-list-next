package bangumi

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const (
	SourceRepo        = "https://github.com/bangumi-data/bangumi-data"
	License           = "CC BY 4.0"
	upstreamDataURL   = "https://raw.githubusercontent.com/bangumi-data/bangumi-data/master/dist/data.json"
	upstreamCommitURL = "https://api.github.com/repos/bangumi-data/bangumi-data/commits/master"
	refreshEvery      = 24 * time.Hour
	snapshotFileName  = "bangumi-tmdb.json"
)

//go:embed snapshot.json
var embeddedSnapshot []byte

// Snapshot is the on-disk / embedded subset of bangumi-data.
type Snapshot struct {
	Source      string           `json:"source"`
	Commit      string           `json:"commit"`
	License     string           `json:"license"`
	GeneratedAt string           `json:"generatedAt"`
	Note        string           `json:"note,omitempty"`
	Items       map[string]Entry `json:"items"`
}

// Store is an in-memory Bangumi→TMDb map. Startup loads the embedded snapshot
// and, if present, a newer file under the PocketBase data directory. Upstream
// refreshes run in the background and never block process start; a failed
// refresh leaves the last good map in place.
type Store struct {
	mu        sync.RWMutex
	byID      map[int]Entry
	meta      Snapshot
	client    *http.Client
	once      sync.Once
	userAgent string
}

func NewStore() *Store {
	s := &Store{
		byID: map[int]Entry{},
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
	if err := s.LoadSnapshot(embeddedSnapshot); err != nil {
		s.byID = map[int]Entry{}
	}
	return s
}

func (s *Store) LoadSnapshot(data []byte) error {
	var snap Snapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return err
	}
	byID := make(map[int]Entry, len(snap.Items))
	for key, entry := range snap.Items {
		id, err := strconv.Atoi(key)
		if err != nil || id <= 0 {
			continue
		}
		byID[id] = entry
	}
	s.mu.Lock()
	s.byID = byID
	s.meta = snap
	s.mu.Unlock()
	return nil
}

// LoadFile replaces the map when path exists and parses. A missing file is
// not an error. A corrupt file returns an error and leaves the current map.
func (s *Store) LoadFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	return s.LoadSnapshot(data)
}

func (s *Store) Lookup(bgmID int) (Entry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.byID[bgmID]
	return entry, ok
}

func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.byID)
}

func (s *Store) Meta() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	meta := s.meta
	meta.Items = nil
	return meta
}

// Remember records a verified season so later requests skip TMDb.
// It does nothing once a season was explicit in the dataset or a previous remember.
func (s *Store) Remember(bgmID int, season int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.byID[bgmID]
	if !ok || entry.SeasonExplicit {
		return
	}
	entry.TmdbSeasonNumber = season
	entry.SeasonExplicit = true
	s.byID[bgmID] = entry
}

// Start loads the last-good file from the app data directory and refreshes
// from upstream in the background. Safe to call more than once.
func (s *Store) Start(app core.App, userAgent string) {
	s.once.Do(func() {
		s.userAgent = userAgent
		path := filepath.Join(app.DataDir(), snapshotFileName)
		if err := s.LoadFile(path); err != nil {
			app.Logger().Warn("bangumi snapshot file unreadable; keeping embedded snapshot", "error", err)
		}
		go s.loop(app.Logger(), path)
	})
}

type snapshotLogger interface {
	Warn(msg string, args ...any)
	Info(msg string, args ...any)
}

func (s *Store) loop(log snapshotLogger, path string) {
	s.refresh(log, path, upstreamDataURL, upstreamCommitURL)
	ticker := time.NewTicker(refreshEvery)
	defer ticker.Stop()
	for range ticker.C {
		s.refresh(log, path, upstreamDataURL, upstreamCommitURL)
	}
}

func (s *Store) refresh(log snapshotLogger, path, dataURL, commitURL string) {
	snap, err := s.fetchSnapshot(dataURL, commitURL)
	if err != nil {
		log.Warn("bangumi snapshot refresh failed; keeping last good snapshot", "error", err)
		return
	}
	if err := s.storeSnapshot(snap); err != nil {
		log.Warn("bangumi snapshot apply failed", "error", err)
		return
	}
	if err := writeSnapshotFile(path, snap); err != nil {
		log.Warn("bangumi snapshot disk write failed; memory copy is updated", "error", err, "path", path)
		return
	}
	log.Info("bangumi snapshot refreshed", "items", len(snap.Items), "commit", snap.Commit)
}

func (s *Store) fetchSnapshot(dataURL, commitURL string) (Snapshot, error) {
	commit, commitErr := s.fetchCommit(commitURL)
	dataURLToGet := dataURL
	if commitErr == nil && commit != "" && dataURL == upstreamDataURL {
		dataURLToGet = "https://raw.githubusercontent.com/bangumi-data/bangumi-data/" + commit + "/dist/data.json"
	}
	body, err := s.get(dataURLToGet)
	if err != nil && dataURLToGet != dataURL {
		body, err = s.get(dataURL)
	}
	if err != nil {
		return Snapshot{}, err
	}
	items, err := ParseDataset(body)
	if err != nil {
		return Snapshot{}, err
	}
	if len(items) == 0 {
		return Snapshot{}, fmt.Errorf("upstream snapshot contained no mappings")
	}
	if commit == "" {
		commit = "master"
	}
	return Snapshot{
		Source:      SourceRepo,
		Commit:      commit,
		License:     License,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Note:        snapshotNote,
		Items:       entriesToStrings(items),
	}, nil
}

func (s *Store) fetchCommit(commitURL string) (string, error) {
	if commitURL == "" {
		return "", fmt.Errorf("no commit url")
	}
	body, err := s.get(commitURL)
	if err != nil {
		return "", err
	}
	var doc struct {
		SHA string `json:"sha"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return "", err
	}
	if doc.SHA == "" {
		return "", fmt.Errorf("commit response missing sha")
	}
	return doc.SHA, nil
}

func (s *Store) get(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if s.userAgent != "" {
		req.Header.Set("User-Agent", s.userAgent)
	}
	req.Header.Set("Accept", "application/json")
	client := s.client
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode == http.StatusTooManyRequests {
		return nil, fmt.Errorf("upstream status 429 retry-after %s", res.Header.Get("Retry-After"))
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("upstream status %d", res.StatusCode)
	}
	return body, nil
}

func (s *Store) storeSnapshot(snap Snapshot) error {
	encoded, err := encodeSnapshot(snap)
	if err != nil {
		return err
	}
	return s.LoadSnapshot(encoded)
}

const snapshotNote = "Subset of bangumi-data dist/data.json (CC BY 4.0): Bangumi subject id → TMDb. seasonExplicit is false when the source id was tv/<id> without a season; tmdbSeasonNumber is then 1 until verified."

func entriesToStrings(items map[int]Entry) map[string]Entry {
	out := make(map[string]Entry, len(items))
	for id, entry := range items {
		out[strconv.Itoa(id)] = entry
	}
	return out
}

func encodeSnapshot(snap Snapshot) ([]byte, error) {
	keys := make([]string, 0, len(snap.Items))
	for key := range snap.Items {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	var buf bytes.Buffer
	buf.WriteString(`{"source":`)
	writeJSONString(&buf, snap.Source)
	buf.WriteString(`,"commit":`)
	writeJSONString(&buf, snap.Commit)
	buf.WriteString(`,"license":`)
	writeJSONString(&buf, snap.License)
	buf.WriteString(`,"generatedAt":`)
	writeJSONString(&buf, snap.GeneratedAt)
	buf.WriteString(`,"note":`)
	writeJSONString(&buf, snap.Note)
	buf.WriteString(`,"items":{`)
	for i, key := range keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		writeJSONString(&buf, key)
		buf.WriteByte(':')
		raw, err := json.Marshal(snap.Items[key])
		if err != nil {
			return nil, err
		}
		buf.Write(raw)
	}
	buf.WriteString("}}")
	return buf.Bytes(), nil
}

func writeJSONString(buf *bytes.Buffer, value string) {
	raw, _ := json.Marshal(value)
	buf.Write(raw)
}

func writeSnapshotFile(path string, snap Snapshot) error {
	raw, err := encodeSnapshot(snap)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// WriteSnapshotFile writes a snapshot for the generator command.
func WriteSnapshotFile(path string, snap Snapshot) error {
	if snap.Note == "" {
		snap.Note = snapshotNote
	}
	return writeSnapshotFile(path, snap)
}
