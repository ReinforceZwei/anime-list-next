package config

import "os"

const (
	DefaultDevSeedEmail    = "dev@example.com"
	DefaultDevSeedPassword = "devdevdev"
)

type AppConfig struct {
	DisableRegister   bool
	TmdbApiKey        string
	SentryDsn         string
	SentryEnvironment string
	DevSeed           bool
	DevSeedEmail      string
	DevSeedPassword   string
}

func Load() AppConfig {
	return AppConfig{
		DisableRegister:   os.Getenv("DISABLE_REGISTER") == "true",
		TmdbApiKey:        os.Getenv("TMDB_API_KEY"),
		SentryDsn:         os.Getenv("SENTRY_DSN"),
		SentryEnvironment: os.Getenv("SENTRY_ENVIRONMENT"),
		DevSeed:           os.Getenv("DEV_SEED") != "false",
		DevSeedEmail:      envOrDefault("DEV_SEED_EMAIL", DefaultDevSeedEmail),
		DevSeedPassword:   envOrDefault("DEV_SEED_PASSWORD", DefaultDevSeedPassword),
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
