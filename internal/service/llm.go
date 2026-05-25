package service

import "context"

// LLMAskResult is the outcome of a successful Ask LLM request.
type LLMAskResult struct {
	Answer          string
	Provider        string
	Model           string
	CurrentWeek     int
	UsedPredictions bool
}

// LLMService handles Ask LLM requests (validation, context, provider call).
type LLMService interface {
	Ask(ctx context.Context, message string) (LLMAskResult, error)
}
