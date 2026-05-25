package config

import (
	"strings"
	"testing"
)

func TestLoad_ProductionRequiresDatabaseURL(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", "prod-secret")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("expected DATABASE_URL error, got %v", err)
	}
}

func TestLoad_ProductionRequiresJWTSecret(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://u:p@db:5432/league?sslmode=disable")
	t.Setenv("JWT_SECRET", "")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("expected JWT_SECRET error, got %v", err)
	}
}

func TestLoad_LocalDefaultsWhenUnset(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", "")
	t.Setenv("HTTP_ADDR", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DatabaseURL != localDatabaseURLDefault {
		t.Fatalf("DatabaseURL = %q", cfg.DatabaseURL)
	}
	if cfg.JWTSecret != localJWTSecretDefault {
		t.Fatalf("JWTSecret not set to local default")
	}
	if cfg.HTTPAddr != ":8080" {
		t.Fatalf("HTTPAddr = %q", cfg.HTTPAddr)
	}
	if cfg.AppEnv != "local" {
		t.Fatalf("AppEnv = %q", cfg.AppEnv)
	}
}

func TestLoad_HTTPAddrFromAppPort(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	t.Setenv("DATABASE_URL", "postgres://league:league@localhost:5433/league?sslmode=disable")
	t.Setenv("JWT_SECRET", "test")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("APP_PORT", "9090")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.HTTPAddr != ":9090" {
		t.Fatalf("HTTPAddr = %q, want :9090", cfg.HTTPAddr)
	}
}

func TestLoad_LLMDefaultsWhenDisabled(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	t.Setenv("DATABASE_URL", "postgres://league:league@localhost:5433/league?sslmode=disable")
	t.Setenv("JWT_SECRET", "test")
	t.Setenv("LLM_ENABLED", "false")
	t.Setenv("LLM_API_KEY", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.LLM.Enabled {
		t.Fatal("LLM should be disabled")
	}
	if cfg.LLM.Provider != defaultLLMProvider {
		t.Fatalf("Provider = %q", cfg.LLM.Provider)
	}
	if cfg.LLM.Model != defaultLLMModel {
		t.Fatalf("Model = %q", cfg.LLM.Model)
	}
	if cfg.LLM.TimeoutSeconds != defaultLLMTimeoutSeconds {
		t.Fatalf("TimeoutSeconds = %d", cfg.LLM.TimeoutSeconds)
	}
	if cfg.LLM.MaxPromptChars != defaultLLMMaxPromptChars {
		t.Fatalf("MaxPromptChars = %d", cfg.LLM.MaxPromptChars)
	}
	if cfg.LLM.APIKey != "" {
		t.Fatal("APIKey should be empty when disabled")
	}
}

func TestLoad_LLMEnabledRequiresAPIKey(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	t.Setenv("DATABASE_URL", "postgres://league:league@localhost:5433/league?sslmode=disable")
	t.Setenv("JWT_SECRET", "test")
	t.Setenv("LLM_ENABLED", "true")
	t.Setenv("LLM_API_KEY", "")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "LLM_API_KEY") {
		t.Fatalf("expected LLM_API_KEY error, got %v", err)
	}
}

func TestLoad_LLMEnabledWithAPIKey(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	t.Setenv("DATABASE_URL", "postgres://league:league@localhost:5433/league?sslmode=disable")
	t.Setenv("JWT_SECRET", "test")
	t.Setenv("LLM_ENABLED", "true")
	t.Setenv("LLM_API_KEY", "secret-key")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.LLM.Enabled || cfg.LLM.APIKey != "secret-key" {
		t.Fatalf("LLM = %+v", cfg.LLM)
	}
}

func TestLLMConfig_LogSummaryNeverContainsAPIKey(t *testing.T) {
	summary := LLMConfig{
		Enabled: true,
		Provider: "gemini",
		Model: "gemini-2.5-flash",
		APIKey: "super-secret-key",
		TimeoutSeconds: 20,
		MaxPromptChars: 1000,
	}.LogSummary()
	if strings.Contains(summary, "super-secret") {
		t.Fatalf("LogSummary leaked API key: %s", summary)
	}
}
