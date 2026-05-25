package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/version"
)

const (
	localJWTSecretDefault  = "local-dev-only-jwt-secret-not-for-production"
	localDatabaseURLDefault = "postgres://league:league@localhost:5433/league?sslmode=disable"
)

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
	LLM                 LLMConfig
}

// Load reads configuration from environment variables with sensible defaults.
// Optional missing values log warnings; required values return an error at startup.
func Load() (Config, error) {
	appEnv := envOrWarn("APP_ENV", "local")

	databaseURL, err := loadDatabaseURL(appEnv)
	if err != nil {
		return Config{}, err
	}

	jwtSecret, err := loadJWTSecret(appEnv)
	if err != nil {
		return Config{}, err
	}

	httpAddr := loadHTTPAddr()

	llm, err := loadLLM()
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		HTTPAddr:            httpAddr,
		DatabaseURL:         databaseURL,
		SimSeed:             envInt64OrWarn("SIMULATION_SEED", 42),
		Version:             envOrWarn("VERSION", version.Version),
		Commit:              envOrWarn("COMMIT", version.Commit),
		BuildTime:           envOrWarn("BUILD_TIME", version.BuildTime),
		AppEnv:              appEnv,
		JWTSecret:           jwtSecret,
		JWTExpiresInMinutes: int(envInt64OrWarn("JWT_EXPIRES_IN_MINUTES", 60)),
		LLM:                 llm,
	}
	return cfg, nil
}

func isProductionEnv(appEnv string) bool {
	return appEnv == "production"
}

func loadDatabaseURL(appEnv string) (string, error) {
	if v := os.Getenv("DATABASE_URL"); v != "" {
		return v, nil
	}
	if isProductionEnv(appEnv) {
		return "", fmt.Errorf("DATABASE_URL is required when APP_ENV=production")
	}
	warnDefault("DATABASE_URL", localDatabaseURLDefault)
	return localDatabaseURLDefault, nil
}

func loadJWTSecret(appEnv string) (string, error) {
	if v := os.Getenv("JWT_SECRET"); v != "" {
		return v, nil
	}
	if isProductionEnv(appEnv) {
		return "", fmt.Errorf("JWT_SECRET is required when APP_ENV=production")
	}
	warnDefault("JWT_SECRET", "(local development placeholder)")
	return localJWTSecretDefault, nil
}

func loadHTTPAddr() string {
	if v := os.Getenv("HTTP_ADDR"); v != "" {
		return v
	}
	if port := os.Getenv("APP_PORT"); port != "" {
		addr := ":" + port
		log.Printf("HTTP_ADDR not set, using APP_PORT %s", addr)
		return addr
	}
	warnDefault("HTTP_ADDR", ":8080")
	return ":8080"
}

func envOrWarn(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	warnDefault(key, fallback)
	return fallback
}

func envInt64OrWarn(key string, fallback int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		warnDefault(key, strconv.FormatInt(fallback, 10))
		return fallback
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		log.Printf("%s invalid (%q), using default %d", key, v, fallback)
		return fallback
	}
	return n
}

func warnDefault(key, value string) {
	log.Printf("%s not set, using default %s", key, value)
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
	return fmt.Sprintf("env=%s http=%s llm=%s", c.AppEnv, c.HTTPAddr, c.LLM.LogSummary())
}
