package llmprovider

import (
	"fmt"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/config"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/llm"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/llm/gemini"
)

// NewClient builds an LLM client from application configuration.
func NewClient(cfg config.LLMConfig) (llm.Client, error) {
	if !cfg.Enabled {
		return llm.DisabledClient{}, nil
	}

	switch cfg.Provider {
	case "gemini":
		return gemini.NewClient(cfg)
	default:
		return nil, fmt.Errorf("unsupported LLM_PROVIDER: %s", cfg.Provider)
	}
}
