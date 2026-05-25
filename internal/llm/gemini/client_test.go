package gemini

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/config"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/llm"
)

func TestComplete_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get(apiKeyHeader); got != "secret-key" {
			t.Fatalf("api key header = %q", got)
		}
		var body generateContentRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if body.SystemInstruction == nil || len(body.SystemInstruction.Parts) == 0 {
			t.Fatal("expected system instruction")
		}
		if len(body.Contents) != 1 || body.Contents[0].Role != "user" {
			t.Fatalf("contents = %+v", body.Contents)
		}
		if !strings.Contains(body.Contents[0].Parts[0].Text, "Who leads?") {
			t.Fatalf("user text = %q", body.Contents[0].Parts[0].Text)
		}

		_ = json.NewEncoder(w).Encode(generateContentResponse{
			Candidates: []struct {
				Content struct {
					Parts []part `json:"parts"`
				} `json:"content"`
			}{
				{Content: struct {
					Parts []part `json:"parts"`
				}{Parts: []part{{Text: "Arsenal leads on points."}}}},
			},
		})
	}))
	defer srv.Close()

	client, err := NewClient(config.LLMConfig{
		Model:          "gemini-2.5-flash",
		APIKey:         "secret-key",
		TimeoutSeconds: 5,
	}, WithGenerateURL(srv.URL), WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	prompt := llm.BuiltPrompt{
		SystemInstruction: "You are an analyst.",
		LeagueContextJSON: `{"current_week":1}`,
		UserMessage:       "Who leads?",
	}

	resp, err := client.Complete(context.Background(), llm.Request{BuiltPrompt: prompt})
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if resp.Answer != "Arsenal leads on points." {
		t.Fatalf("answer = %q", resp.Answer)
	}
	if resp.Model != "gemini-2.5-flash" {
		t.Fatalf("model = %q", resp.Model)
	}
}

func TestComplete_Non2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"invalid model","status":"INVALID_ARGUMENT"}}`))
	}))
	defer srv.Close()

	client, err := NewClient(config.LLMConfig{
		Model:          "bad-model",
		APIKey:         "key",
		TimeoutSeconds: 5,
	}, WithGenerateURL(srv.URL), WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, err = client.Complete(context.Background(), llm.Request{
		BuiltPrompt: llm.BuiltPrompt{UserMessage: "hello", LeagueContextJSON: "{}"},
	})
	if !errors.Is(err, llm.ErrProviderHTTP) {
		t.Fatalf("err = %v, want ErrProviderHTTP", err)
	}
	if strings.Contains(err.Error(), "key") {
		t.Fatalf("error must not mention api key: %v", err)
	}
}

func TestComplete_MalformedJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`not-json`))
	}))
	defer srv.Close()

	client, err := NewClient(config.LLMConfig{
		Model:          "gemini-2.5-flash",
		APIKey:         "key",
		TimeoutSeconds: 5,
	}, WithGenerateURL(srv.URL), WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, err = client.Complete(context.Background(), llm.Request{
		BuiltPrompt: llm.BuiltPrompt{UserMessage: "hi", LeagueContextJSON: "{}"},
	})
	if !errors.Is(err, llm.ErrMalformedResponse) {
		t.Fatalf("err = %v, want ErrMalformedResponse", err)
	}
}

func TestComplete_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	httpClient := srv.Client()
	httpClient.Timeout = 20 * time.Millisecond

	client, err := NewClient(config.LLMConfig{
		Model:          "gemini-2.5-flash",
		APIKey:         "key",
		TimeoutSeconds: 1,
	}, WithGenerateURL(srv.URL), WithHTTPClient(httpClient))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, err = client.Complete(context.Background(), llm.Request{
		BuiltPrompt: llm.BuiltPrompt{UserMessage: "slow", LeagueContextJSON: "{}"},
	})
	if !errors.Is(err, llm.ErrTimeout) {
		t.Fatalf("err = %v, want ErrTimeout", err)
	}
}

func TestComplete_EmptyAnswer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"   "}]}}]}`))
	}))
	defer srv.Close()

	client, err := NewClient(config.LLMConfig{
		Model:          "gemini-2.5-flash",
		APIKey:         "key",
		TimeoutSeconds: 5,
	}, WithGenerateURL(srv.URL), WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, err = client.Complete(context.Background(), llm.Request{
		BuiltPrompt: llm.BuiltPrompt{UserMessage: "hi", LeagueContextJSON: "{}"},
	})
	if !errors.Is(err, llm.ErrEmptyAnswer) {
		t.Fatalf("err = %v, want ErrEmptyAnswer", err)
	}
}

func TestNewClient_MissingAPIKey(t *testing.T) {
	_, err := NewClient(config.LLMConfig{Model: "gemini-2.5-flash"})
	if !errors.Is(err, llm.ErrMissingAPIKey) {
		t.Fatalf("err = %v, want ErrMissingAPIKey", err)
	}
}

func TestGenerateContentURL_EncodesModel(t *testing.T) {
	got := generateContentURL("https://example.com/v1beta", "models/foo")
	want := "https://example.com/v1beta/models/models%2Ffoo:generateContent"
	if got != want {
		t.Fatalf("url = %q, want %q", got, want)
	}
}
