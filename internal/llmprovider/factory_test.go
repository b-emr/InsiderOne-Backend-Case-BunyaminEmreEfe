package llmprovider

import (
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/config"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/llm"
)

func TestNewClient_WhenDisabled(t *testing.T) {
	client, err := NewClient(config.LLMConfig{Enabled: false})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, ok := client.(llm.DisabledClient); !ok {
		t.Fatalf("client type = %T, want DisabledClient", client)
	}
}

func TestNewClient_WhenEnabled_ReturnsGeminiClient(t *testing.T) {
	client, err := NewClient(config.LLMConfig{
		Enabled:  true,
		Provider: "gemini",
		Model:    "gemini-2.5-flash",
		APIKey:   "test-key",
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if client == nil {
		t.Fatal("expected non-nil client")
	}
	if _, ok := client.(llm.DisabledClient); ok {
		t.Fatal("expected Gemini client, got DisabledClient")
	}
}

func TestNewClient_UnsupportedProvider(t *testing.T) {
	_, err := NewClient(config.LLMConfig{
		Enabled:  true,
		Provider: "openai",
		APIKey:   "key",
	})
	if err == nil {
		t.Fatal("expected unsupported provider error")
	}
}
