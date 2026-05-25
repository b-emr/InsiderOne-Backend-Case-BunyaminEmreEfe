package llm

import (
	"context"
	"errors"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/config"
)

func TestDisabledClient_ReturnsErrDisabled(t *testing.T) {
	var client Client = DisabledClient{}
	_, err := client.Complete(context.Background(), Request{Prompt: "hello"})
	if !errors.Is(err, ErrDisabled) {
		t.Fatalf("err = %v, want ErrDisabled", err)
	}
}

func TestNewClient_WhenDisabled(t *testing.T) {
	client, err := NewClient(config.LLMConfig{Enabled: false})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, ok := client.(DisabledClient); !ok {
		t.Fatalf("client type = %T, want DisabledClient", client)
	}
}

func TestNewClient_WhenEnabled_ReturnsPendingProvider(t *testing.T) {
	client, err := NewClient(config.LLMConfig{
		Enabled:  true,
		Provider: "gemini",
		Model:    "gemini-2.5-flash",
		APIKey:   "test-key",
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = client.Complete(context.Background(), Request{Prompt: "hi"})
	if !errors.Is(err, ErrProviderNotImplemented) {
		t.Fatalf("Complete err = %v", err)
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
