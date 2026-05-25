package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/config"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/llm"
)

// LLMServiceImpl orchestrates league context, prompts, and the LLM client.
type LLMServiceImpl struct {
	enabled        bool
	provider       string
	maxPromptChars int
	client         llm.Client
	contextBuilder *llm.LeagueContextBuilder
	promptBuilder  *llm.PromptBuilder
}

// NewLLMService constructs the Ask LLM service.
func NewLLMService(cfg config.LLMConfig, client llm.Client, contextBuilder *llm.LeagueContextBuilder) *LLMServiceImpl {
	return &LLMServiceImpl{
		enabled:        cfg.Enabled,
		provider:       cfg.Provider,
		maxPromptChars: cfg.MaxPromptChars,
		client:         client,
		contextBuilder: contextBuilder,
		promptBuilder:  llm.NewPromptBuilder(cfg.MaxPromptChars),
	}
}

// Ask validates input, builds context and prompt, and calls the LLM provider.
func (s *LLMServiceImpl) Ask(ctx context.Context, message string) (LLMAskResult, error) {
	if !s.enabled {
		return LLMAskResult{}, ErrLLMDisabled
	}
	if s.client == nil || s.contextBuilder == nil {
		return LLMAskResult{}, fmt.Errorf("llm service not configured")
	}

	trimmed, err := validateLLMMessage(message, s.maxPromptChars)
	if err != nil {
		return LLMAskResult{}, err
	}

	leagueCtx, err := s.contextBuilder.Build(ctx)
	if err != nil {
		return LLMAskResult{}, fmt.Errorf("build league context: %w", err)
	}

	built, err := s.promptBuilder.Build(leagueCtx, trimmed)
	if err != nil {
		return LLMAskResult{}, err
	}

	completion, err := s.client.Complete(ctx, llm.Request{BuiltPrompt: built})
	if err != nil {
		return LLMAskResult{}, mapLLMClientError(err)
	}

	return LLMAskResult{
		Answer:          completion.Answer,
		Provider:        s.provider,
		Model:           completion.Model,
		CurrentWeek:     leagueCtx.CurrentWeek,
		UsedPredictions: leagueCtx.PredictionsAvailable && len(leagueCtx.Predictions) > 0,
	}, nil
}

func validateLLMMessage(message string, maxChars int) (string, error) {
	trimmed := strings.TrimSpace(message)
	if trimmed == "" {
		return "", ErrLLMMessageRequired
	}
	if maxChars > 0 && utf8.RuneCountInString(trimmed) > maxChars {
		return "", ErrLLMMessageTooLong
	}
	return trimmed, nil
}

func mapLLMClientError(err error) error {
	switch {
	case errors.Is(err, llm.ErrDisabled):
		return ErrLLMDisabled
	case errors.Is(err, llm.ErrTimeout):
		return ErrLLMProviderTimeout
	case errors.Is(err, llm.ErrProviderHTTP),
		errors.Is(err, llm.ErrMalformedResponse),
		errors.Is(err, llm.ErrEmptyAnswer):
		return ErrLLMProviderFailed
	default:
		return ErrLLMProviderFailed
	}
}
