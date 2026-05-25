package response

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
)

func TestAskLLMFromService_MapsFields(t *testing.T) {
	out := AskLLMFromService(service.LLMAskResult{
		Answer:          "Answer text",
		Provider:        "gemini",
		Model:           "gemini-2.5-flash",
		CurrentWeek:     3,
		UsedPredictions: true,
	})

	if out.Answer != "Answer text" || out.Provider != "gemini" || out.Model != "gemini-2.5-flash" {
		t.Fatalf("unexpected mapping: %+v", out)
	}
	if out.CurrentWeek != 3 || !out.UsedPredictions {
		t.Fatalf("metadata = %+v", out)
	}

	raw, err := json.Marshal(out)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	lower := strings.ToLower(string(raw))
	for _, forbidden := range []string{"api_key", "prompt", "secret", "password"} {
		if strings.Contains(lower, forbidden) {
			t.Fatalf("response must not contain %q", forbidden)
		}
	}
}
