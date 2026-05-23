package config

import (
	"fmt"
	"os"
)

// Config holds runtime settings loaded from the environment.
type Config struct {
	HTTPAddr    string
	DatabaseURL string
	SimSeed     int64
}

// Load reads configuration from environment variables with sensible defaults.
func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:    envOrDefault("HTTP_ADDR", ":8080"),
		DatabaseURL: envOrDefault("DATABASE_URL", "postgres://league:league@localhost:5433/league?sslmode=disable"),
		SimSeed:     42,
	}
	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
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
