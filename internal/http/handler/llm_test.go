package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
)

type stubLLMService struct {
	result service.LLMAskResult
	err    error
	asked  string
}

func (s *stubLLMService) Ask(_ context.Context, message string) (service.LLMAskResult, error) {
	s.asked = message
	return s.result, s.err
}

func TestLLMHandler_Ask_ServiceNotConfigured(t *testing.T) {
	h := LLMHandler{llm: nil}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/llm/ask", bytes.NewBufferString(`{"message":"hi"}`))
	rec := httptest.NewRecorder()

	h.Ask(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestLLMHandler_Ask_InvalidJSON(t *testing.T) {
	h := LLMHandler{llm: &stubLLMService{}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/llm/ask", bytes.NewBufferString(`{`))
	rec := httptest.NewRecorder()

	h.Ask(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestLLMHandler_Ask_EmptyMessage(t *testing.T) {
	h := LLMHandler{llm: &stubLLMService{}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/llm/ask", bytes.NewBufferString(`{"message":"  "}`))
	rec := httptest.NewRecorder()

	h.Ask(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestLLMHandler_Ask_Disabled(t *testing.T) {
	h := LLMHandler{llm: &stubLLMService{err: service.ErrLLMDisabled}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/llm/ask", bytes.NewBufferString(`{"message":"hello"}`))
	rec := httptest.NewRecorder()

	h.Ask(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestLLMHandler_Ask_Success(t *testing.T) {
	svc := &stubLLMService{
		result: service.LLMAskResult{
			Answer:          "Top team is Arsenal.",
			Provider:        "gemini",
			Model:           "gemini-2.5-flash",
			CurrentWeek:     2,
			UsedPredictions: false,
		},
	}
	h := LLMHandler{llm: svc}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/llm/ask", bytes.NewBufferString(`{"message":"Who leads?"}`))
	rec := httptest.NewRecorder()

	h.Ask(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if svc.asked != "Who leads?" {
		t.Fatalf("asked = %q", svc.asked)
	}

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["answer"] != "Top team is Arsenal." {
		t.Fatalf("answer = %v", body["answer"])
	}
	if _, ok := body["prompt"]; ok {
		t.Fatal("must not expose prompt")
	}
}

func TestLLMHandler_Ask_ProviderTimeout(t *testing.T) {
	h := LLMHandler{llm: &stubLLMService{err: service.ErrLLMProviderTimeout}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/llm/ask", bytes.NewBufferString(`{"message":"hello"}`))
	rec := httptest.NewRecorder()

	h.Ask(rec, req)

	if rec.Code != http.StatusGatewayTimeout {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestLLMHandler_Ask_ProviderFailed(t *testing.T) {
	h := LLMHandler{llm: &stubLLMService{err: service.ErrLLMProviderFailed}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/llm/ask", bytes.NewBufferString(`{"message":"hello"}`))
	rec := httptest.NewRecorder()

	h.Ask(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestLLMHandler_Ask_MessageTooLongFromService(t *testing.T) {
	h := LLMHandler{llm: &stubLLMService{err: service.ErrLLMMessageTooLong}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/llm/ask", bytes.NewBufferString(`{"message":"too long"}`))
	rec := httptest.NewRecorder()

	h.Ask(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}
