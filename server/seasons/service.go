package seasons

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	tmdb "github.com/cyruzin/golang-tmdb"

	"github.com/ReinforceZwei/anime-list-next/server/config"
	"github.com/ReinforceZwei/anime-list-next/server/seasons/source"
	"github.com/ReinforceZwei/anime-list-next/server/seasons/source/yucwiki"
)

const manualCooldown = 5 * time.Minute

// Service syncs season lineups into PocketBase and serves the manual actions.
type Service struct {
	App         core.App
	Adapter     source.Adapter
	Bangumi     *Bangumi
	Matcher     *Matcher
	HTTP        *http.Client
	SyncEnabled bool
	NoDelay     bool
	SkipCovers  bool

	mu         sync.Mutex
	running    bool
	lastManual map[string]time.Time
}

// New builds the yuc.wiki adapter, Bangumi enrichment, and TMDb matcher.
func New(app core.App, cfg config.AppConfig) *Service {
	httpClient := newHTTPClient()
	var matcher *Matcher
	if cfg.TmdbApiKey != "" {
		client, err := tmdb.Init(cfg.TmdbApiKey)
		if err != nil {
			log.Printf("season sync: tmdb matcher disabled: %v", err)
		} else {
			matcher = &Matcher{Client: client}
		}
	}
	return &Service{
		App:         app,
		Adapter:     &yucwiki.Adapter{Client: httpClient},
		Bangumi:     &Bangumi{HTTP: httpClient},
		Matcher:     matcher,
		HTTP:        httpClient,
		SyncEnabled: cfg.SeasonSyncEnabled,
		lastManual:  map[string]time.Time{},
	}
}

// Register schedules the daily sync and the logged-in routes.
//
// PocketBase cron defaults to UTC. The schedule is installed in Asia/Hong_Kong,
// so "30 4 * * *" is 04:30 Hong Kong time (20:30 UTC the previous evening).
// The ticker checks about once a minute, so the run starts within a minute of 04:30.
func Register(app core.App, cfg config.AppConfig) *Service {
	svc := New(app, cfg)
	app.Cron().SetTimezone(HongKong)
	app.Cron().MustAdd("seasonSync", "30 4 * * *", func() {
		if !svc.SyncEnabled {
			app.Logger().Info("season sync skipped", "reason", "SEASON_SYNC_ENABLED is off")
			return
		}
		svc.RunScheduled(context.Background())
	})
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		svc.RegisterRoutes(se)
		app.Logger().Info("season sync scheduled",
			"cron", "30 4 * * *",
			"timezone", "Asia/Hong_Kong",
			"enabled", svc.SyncEnabled,
		)
		return se.Next()
	})
	return svc
}

// RunScheduled checks the upcoming, current, and previous seasons one after another.
func (s *Service) RunScheduled(ctx context.Context) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		s.App.Logger().Info("season sync skipped", "reason", "already running")
		return
	}
	s.running = true
	s.mu.Unlock()
	defer s.end()
	keys := SyncTargets(time.Now())
	for i, key := range keys {
		if i > 0 {
			if err := s.pause(ctx, 2*time.Second); err != nil {
				return
			}
		}
		s.syncSeason(ctx, key, "cron")
	}
}

// StartManual begins a sync for one season unless one is already running or
// this season was refreshed in the last five minutes.
// status is "started", "running", or "cooldown".
func (s *Service) StartManual(key string) (status string, retryAfter time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return "running", 0
	}
	if last, ok := s.lastManual[key]; ok {
		if wait := manualCooldown - time.Since(last); wait > 0 {
			return "cooldown", wait
		}
	}
	s.running = true
	s.lastManual[key] = time.Now()
	go func() {
		defer s.end()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		s.syncSeason(ctx, key, "manual")
	}()
	return "started", 0
}

func (s *Service) end() {
	s.mu.Lock()
	s.running = false
	s.mu.Unlock()
}
