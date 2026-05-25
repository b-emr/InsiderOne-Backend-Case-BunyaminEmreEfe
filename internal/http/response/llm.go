package response

import "github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"

// AskLLMResponse is the public payload for POST /api/v1/llm/ask.
type AskLLMResponse struct {
	Answer          string `json:"answer"`
	Provider        string `json:"provider"`
	Model           string `json:"model"`
	CurrentWeek     int    `json:"current_week"`
	UsedPredictions bool   `json:"used_predictions"`
}

// AskLLMFromService maps a service result to the API response (no prompt or secrets).
func AskLLMFromService(result service.LLMAskResult) AskLLMResponse {
	return AskLLMResponse{
		Answer:          result.Answer,
		Provider:        result.Provider,
		Model:           result.Model,
		CurrentWeek:     result.CurrentWeek,
		UsedPredictions: result.UsedPredictions,
	}
}
