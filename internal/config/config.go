package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/version"
)

const localJWTSecretDefault = "local-dev-only-jwt-secret-not-for-production"

// Config holds runtime settings loaded from the environment.
type Config struct {
	HTTPAddr            string
	DatabaseURL         string
	SimSeed             int64
	Version             string
	Commit              string
	BuildTime           string
	AppEnv              string
	JWTSecret           string
	JWTExpiresInMinutes int
}

// Load reads configuration from environment variables with sensible defaults.
func Load() (Config, error) {
	appEnv := envOrDefault("APP_ENV", "development")
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		if appEnv == "production" {
			return Config{}, fmt.Errorf("JWT_SECRET is required when APP_ENV=production")
		}
		jwtSecret = localJWTSecretDefault
	}

	cfg := Config{
		HTTPAddr:            envOrDefault("HTTP_ADDR", ":8080"),
		DatabaseURL:         envOrDefault("DATABASE_URL", "postgres://league:league@localhost:5433/league?sslmode=disable"),
		SimSeed:             envInt64OrDefault("SIMULATION_SEED", 42),
		Version:             envOrDefault("VERSION", version.Version),
		Commit:              envOrDefault("COMMIT", version.Commit),
		BuildTime:           envOrDefault("BUILD_TIME", version.BuildTime),
		AppEnv:              appEnv,
		JWTSecret:           jwtSecret,
		JWTExpiresInMinutes: int(envInt64OrDefault("JWT_EXPIRES_IN_MINUTES", 60)),
	}
	return cfg, nil
}

func envInt64OrDefault(key string, fallback int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return fallback
	}
	return n
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// BuildInfo returns release metadata for operational endpoints.
func (c Config) BuildInfo() version.Info {
	return version.Info{
		Version:   c.Version,
		Commit:    c.Commit,
		BuildTime: c.BuildTime,
	}
}

// DSN returns the database connection string.
func (c Config) DSN() string {
	return c.DatabaseURL
}

// Addr returns the HTTP listen address.
func (c Config) Addr() string {
	return c.HTTPAddr
}

// String summarizes non-secret config for logs.
func (c Config) String() string {
	return fmt.Sprintf("http=%s", c.HTTPAddr)
}
