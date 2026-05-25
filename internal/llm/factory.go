package llm

import (
	"context"
	"fmt"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/config"
)

// PendingProviderClient is returned when LLM is enabled but the provider adapter is not implemented yet.
type PendingProviderClient struct {
	Provider string
	Model    string
}

// Complete reports that the provider is not available in this build.
func (c PendingProviderClient) Complete(context.Context, Request) (Response, error) {
	return Response{}, fmt.Errorf("%w: %s", ErrProviderNotImplemented, c.Provider)
}

// NewClient builds an LLM client from application configuration.
func NewClient(cfg config.LLMConfig) (Client, error) {
	if !cfg.Enabled {
		return DisabledClient{}, nil
	}

	switch cfg.Provider {
	case "gemini":
		return PendingProviderClient{Provider: cfg.Provider, Model: cfg.Model}, nil
	default:
		return nil, fmt.Errorf("unsupported LLM_PROVIDER: %s", cfg.Provider)
	}
}
