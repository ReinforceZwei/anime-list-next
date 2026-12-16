package config

import (
	"os"
	"strings"
)

type AppConfig struct {
	DisableRegister   bool
	TmdbApiKey        string
	SentryDsn         string
	SentryEnvironment string
	// SeasonSyncEnabled turns the daily season cron on. It defaults to on.
	// Set SEASON_SYNC_ENABLED=false to stop the schedule; manual refresh still works.
	SeasonSyncEnabled bool
}

func Load() AppConfig {
	return AppConfig{
		DisableRegister:   os.Getenv("DISABLE_REGISTER") == "true",
		TmdbApiKey:        os.Getenv("TMDB_API_KEY"),
		SentryDsn:         os.Getenv("SENTRY_DSN"),
		SentryEnvironment: os.Getenv("SENTRY_ENVIRONMENT"),
		SeasonSyncEnabled: seasonSyncEnabled(os.Getenv("SEASON_SYNC_ENABLED")),
	}
}

func seasonSyncEnabled(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "0", "false", "no", "off":
		return false
	default:
		return true
	}
}
