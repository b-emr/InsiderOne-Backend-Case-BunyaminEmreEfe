package v1

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/config"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/handler"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/llm"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
	"github.com/go-chi/chi/v5"
)

func TestPOSTLLMAsk_UnauthenticatedReturns401(t *testing.T) {
	router := newLLMTestRouter(t, llmTestConfig{enabled: true})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/llm/ask", bytes.NewBufferString(`{"message":"hello"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestPOSTLLMAsk_EmptyMessageReturns400(t *testing.T) {
	router, token := newLLMTestRouterWithToken(t, llmTestConfig{enabled: true})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/llm/ask", bytes.NewBufferString(`{"message":"   "}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestPOSTLLMAsk_DisabledReturns503(t *testing.T) {
	router, token := newLLMTestRouterWithToken(t, llmTestConfig{enabled: false})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/llm/ask", bytes.NewBufferString(`{"message":"Who leads?"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["error"] != service.ErrLLMDisabled.Error() {
		t.Fatalf("error = %q", body["error"])
	}
}

func TestPOSTLLMAsk_MessageTooLongReturns400(t *testing.T) {
	router, token := newLLMTestRouterWithToken(t, llmTestConfig{
		enabled:      true,
		maxPromptRunes: 5,
	})

	long := `{"message":"123456"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/llm/ask", bytes.NewBufferString(long))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestPOSTLLMAsk_TeamAdminAllowed(t *testing.T) {
	teamID := int64(1)
	router, token := newLLMTestRouterWithTeamAdminToken(t, llmTestConfig{
		enabled: true,
		answer:  "Team admin answer.",
	}, teamID)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/llm/ask", bytes.NewBufferString(`{"message":"Who leads?"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestPOSTLLMAsk_FakeClientReturnsAnswer(t *testing.T) {
	router, token := newLLMTestRouterWithToken(t, llmTestConfig{
		enabled:  true,
		provider: "gemini",
		answer:   "Mock league insight.",
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/llm/ask", bytes.NewBufferString(`{"message":"Who leads?"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["answer"] != "Mock league insight." {
		t.Fatalf("answer = %v", resp["answer"])
	}
	if resp["provider"] != "gemini" {
		t.Fatalf("provider = %v", resp["provider"])
	}
	if _, ok := resp["prompt"]; ok {
		t.Fatal("response must not expose internal prompt")
	}
	if _, ok := resp["api_key"]; ok {
		t.Fatal("response must not expose secrets")
	}
}

type llmTestConfig struct {
	enabled        bool
	provider       string
	answer         string
	maxPromptRunes int
}

func newLLMTestRouter(t *testing.T, cfg llmTestConfig) http.Handler {
	t.Helper()
	h, auth := buildLLMTestHandlers(t, cfg)
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		RegisterRoutes(r, h, auth)
	})
	return r
}

func newLLMTestRouterWithToken(t *testing.T, cfg llmTestConfig) (http.Handler, string) {
	t.Helper()
	router := newLLMTestRouter(t, cfg)
	token := loginToken(t, router, "superadmin@league.local", "user1234")
	return router, token
}

func newLLMTestRouterWithTeamAdminToken(t *testing.T, cfg llmTestConfig, teamID int64) (http.Handler, string) {
	t.Helper()
	router := newLLMTestRouter(t, cfg)
	token := loginToken(t, router, "arsenal.admin@league.local", "user1234")
	return router, token
}

func buildLLMTestHandlers(t *testing.T, cfg llmTestConfig) (handler.Handlers, service.AuthService) {
	t.Helper()
	hash := mustAuthzBcryptHash(t, "user1234")
	now := time.Now()
	teamID := int64(1)
	repo := &authzUserRepo{
		byEmail: map[string]domain.User{
			"superadmin@league.local": {
				ID: 1, Email: "superadmin@league.local", PasswordHash: hash,
				Role: domain.RoleSuperAdmin, CreatedAt: now, UpdatedAt: now,
			},
			"arsenal.admin@league.local": {
				ID: 2, Email: "arsenal.admin@league.local", PasswordHash: hash,
				Role: domain.RoleTeamAdmin, TeamID: &teamID, CreatedAt: now, UpdatedAt: now,
			},
		},
	}
	authSvc := service.NewAuthService(repo, "llm-test-secret", 60)

	maxPrompt := 500
	if cfg.maxPromptRunes > 0 {
		maxPrompt = cfg.maxPromptRunes
	}
	llmCfg := config.LLMConfig{
		Enabled:        cfg.enabled,
		Provider:       "gemini",
		MaxPromptChars: maxPrompt,
	}
	if cfg.provider != "" {
		llmCfg.Provider = cfg.provider
	}

	var client llm.Client = llm.DisabledClient{}
	if cfg.enabled {
		client = &llmTestFakeClient{answer: cfg.answer}
	}

	contextBuilder := llm.NewLeagueContextBuilder(&llmTestContextSource{
		state: domain.LeagueState{CurrentWeek: 2},
		teams: []domain.Team{{ID: 1, Name: "Arsenal"}},
	})
	llmSvc := service.NewLLMService(llmCfg, client, contextBuilder)

	league := &authzLeagueStub{}
	return handler.NewHandlers(authSvc, league, &authzMatchStub{}, nil, nil, &authzTeamStub{}, llmSvc), authSvc
}

type llmTestFakeClient struct {
	answer string
}

func (c *llmTestFakeClient) Complete(context.Context, llm.Request) (llm.Response, error) {
	if c.answer == "" {
		c.answer = "ok"
	}
	return llm.Response{Answer: c.answer, Model: "gemini-2.5-flash"}, nil
}

type llmTestContextSource struct {
	state domain.LeagueState
	teams []domain.Team
}

func (s *llmTestContextSource) LeagueState(context.Context) (domain.LeagueState, error) {
	return s.state, nil
}

func (s *llmTestContextSource) Standings(context.Context) ([]domain.Standing, error) {
	return nil, nil
}

func (s *llmTestContextSource) Teams(context.Context) ([]domain.Team, error) {
	return s.teams, nil
}

func (s *llmTestContextSource) Matches(context.Context) ([]domain.Match, error) {
	return nil, nil
}

func (s *llmTestContextSource) MatchesByWeek(context.Context, int) ([]domain.Match, error) {
	return nil, nil
}

func (s *llmTestContextSource) ChampionshipPredictions(context.Context) ([]domain.ChampionshipPrediction, error) {
	return nil, nil
}
