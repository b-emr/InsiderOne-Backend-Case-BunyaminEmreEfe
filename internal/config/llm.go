package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

const (
	defaultLLMProvider       = "gemini"
	defaultLLMModel          = "gemini-2.5-flash"
	defaultLLMTimeoutSeconds = 20
	defaultLLMMaxPromptChars = 1000
)

// LLMConfig holds Ask LLM feature settings (API key is never logged).
type LLMConfig struct {
	Enabled        bool
	Provider       string
	Model          string
	APIKey         string
	TimeoutSeconds int
	MaxPromptChars int
}

// LogSummary returns a safe one-line description for startup logs (no API key).
func (l LLMConfig) LogSummary() string {
	if !l.Enabled {
		return "disabled"
	}
	return fmt.Sprintf("enabled provider=%s model=%s timeout=%ds max_prompt=%d",
		l.Provider, l.Model, l.TimeoutSeconds, l.MaxPromptChars)
}

func loadLLM() (LLMConfig, error) {
	enabled := envBoolOrWarn("LLM_ENABLED", false)

	cfg := LLMConfig{
		Enabled:        enabled,
		Provider:       envOrWarn("LLM_PROVIDER", defaultLLMProvider),
		Model:          envOrWarn("LLM_MODEL", defaultLLMModel),
		TimeoutSeconds: int(envInt64OrWarn("LLM_TIMEOUT_SECONDS", defaultLLMTimeoutSeconds)),
		MaxPromptChars: int(envInt64OrWarn("LLM_MAX_PROMPT_CHARS", defaultLLMMaxPromptChars)),
	}

	if !enabled {
		return cfg, nil
	}

	cfg.APIKey = os.Getenv("LLM_API_KEY")
	if cfg.APIKey == "" {
		return LLMConfig{}, fmt.Errorf("LLM_API_KEY is required when LLM_ENABLED=true")
	}

	return cfg, nil
}

func envBoolOrWarn(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		warnDefault(key, strconv.FormatBool(fallback))
		return fallback
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		log.Printf("%s invalid (%q), using default %t", key, v, fallback)
		return fallback
	}
	return parsed
}
