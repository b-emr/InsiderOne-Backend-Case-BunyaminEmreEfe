package v1

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/handler"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"
)

func TestPUTTeams_UnauthenticatedReturns401(t *testing.T) {
	router := newAuthzTestRouter(t, authzTestDeps{})

	req := httptest.NewRequest(http.MethodPut, "/api/v1/teams/1", bytes.NewBufferString(`{"attack_power":50,"defense_power":50}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestPUTTeams_TeamAdminCanUpdateOwnTeam(t *testing.T) {
	teamID := int64(1)
	router, tokens := newAuthzTestRouterWithTokens(t, authzTestDeps{
		teamAdminTeamID: &teamID,
	})

	req := httptest.NewRequest(http.MethodPut, "/api/v1/teams/1", bytes.NewBufferString(`{"attack_power":50,"defense_power":50}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+tokens.teamAdmin)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestPUTTeams_TeamAdminCannotUpdateAnotherTeam(t *testing.T) {
	teamID := int64(1)
	router, tokens := newAuthzTestRouterWithTokens(t, authzTestDeps{
		teamAdminTeamID: &teamID,
	})

	req := httptest.NewRequest(http.MethodPut, "/api/v1/teams/2", bytes.NewBufferString(`{"attack_power":50,"defense_power":50}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+tokens.teamAdmin)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestPOSTPlayNextWeek_TeamAdminReturns403(t *testing.T) {
	teamID := int64(1)
	router, tokens := newAuthzTestRouterWithTokens(t, authzTestDeps{
		teamAdminTeamID: &teamID,
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/league/play-next-week", nil)
	req.Header.Set("Authorization", "Bearer "+tokens.teamAdmin)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestPOSTPlayNextWeek_SuperAdminReturns200(t *testing.T) {
	router, tokens := newAuthzTestRouterWithTokens(t, authzTestDeps{})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/league/play-next-week", nil)
	req.Header.Set("Authorization", "Bearer "+tokens.superAdmin)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestPOSTLeagueReset_UnauthenticatedReturns401(t *testing.T) {
	router := newAuthzTestRouter(t, authzTestDeps{})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/league/reset", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

type authzTestTokens struct {
	superAdmin string
	teamAdmin  string
}

type authzTestDeps struct {
	teamAdminTeamID *int64
}

func newAuthzTestRouter(t *testing.T, deps authzTestDeps) http.Handler {
	t.Helper()
	h, auth := buildAuthzHandlers(t, deps)
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		RegisterRoutes(r, h, auth)
	})
	return r
}

func newAuthzTestRouterWithTokens(t *testing.T, deps authzTestDeps) (http.Handler, authzTestTokens) {
	t.Helper()
	h, auth := buildAuthzHandlers(t, deps)
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		RegisterRoutes(r, h, auth)
	})

	superToken := loginToken(t, r, "superadmin@league.local", "user1234")
	teamToken := loginToken(t, r, "arsenal.admin@league.local", "user1234")
	return r, authzTestTokens{superAdmin: superToken, teamAdmin: teamToken}
}

func buildAuthzHandlers(t *testing.T, deps authzTestDeps) (handler.Handlers, service.AuthService) {
	t.Helper()
	hash := mustAuthzBcryptHash(t, "user1234")
	now := time.Now()
	teamID := deps.teamAdminTeamID
	if teamID == nil {
		id := int64(1)
		teamID = &id
	}

	repo := &authzUserRepo{
		byEmail: map[string]domain.User{
			"superadmin@league.local": {
				ID: 1, Email: "superadmin@league.local", PasswordHash: hash,
				Role: domain.RoleSuperAdmin, CreatedAt: now, UpdatedAt: now,
			},
			"arsenal.admin@league.local": {
				ID: 2, Email: "arsenal.admin@league.local", PasswordHash: hash,
				Role: domain.RoleTeamAdmin, TeamID: teamID, CreatedAt: now, UpdatedAt: now,
			},
		},
	}
	authSvc := service.NewAuthService(repo, "authz-test-secret", 60)

	league := &authzLeagueStub{}
	teamSvc := &authzTeamStub{}

	return handler.NewHandlers(authSvc, league, &authzMatchStub{}, nil, nil, teamSvc, nil), authSvc
}

func loginToken(t *testing.T, router http.Handler, email, password string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s status = %d, body = %s", email, rec.Code, rec.Body.String())
	}
	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode login: %v", err)
	}
	token, _ := resp["access_token"].(string)
	if token == "" {
		t.Fatal("missing access_token")
	}
	return token
}

type authzUserRepo struct {
	byEmail map[string]domain.User
}

func (r *authzUserRepo) GetByEmail(_ context.Context, email string) (domain.User, error) {
	u, ok := r.byEmail[email]
	if !ok {
		return domain.User{}, repository.ErrNotFound
	}
	return u, nil
}

func (r *authzUserRepo) GetByID(_ context.Context, id int64) (domain.User, error) {
	return domain.User{}, repository.ErrNotFound
}

type authzLeagueStub struct {
	playNextCalled bool
}

func (s *authzLeagueStub) Reset(context.Context) error { return nil }

func (s *authzLeagueStub) Table(context.Context) ([]domain.Standing, error) {
	return nil, nil
}

func (s *authzLeagueStub) PlayNextWeek(context.Context) ([]domain.Match, error) {
	s.playNextCalled = true
	return []domain.Match{}, nil
}

func (s *authzLeagueStub) PlayAll(context.Context) ([]domain.Match, error) {
	return nil, nil
}

func (s *authzLeagueStub) State(context.Context) (domain.LeagueState, error) {
	return domain.LeagueState{}, nil
}

var _ service.LeagueService = (*authzLeagueStub)(nil)

type authzMatchStub struct{}

func (s *authzMatchStub) List(context.Context) ([]domain.Match, error) { return nil, nil }
func (s *authzMatchStub) ListByWeek(context.Context, int) ([]domain.Match, error) {
	return nil, nil
}
func (s *authzMatchStub) UpdateResult(context.Context, int64, domain.Score) (domain.Match, error) {
	return domain.Match{}, nil
}
func (s *authzMatchStub) Weeks(context.Context) ([]int, error) { return nil, nil }

var _ service.MatchService = (*authzMatchStub)(nil)

type authzTeamStub struct{}

func (s *authzTeamStub) GetDetails(context.Context, int64) (service.TeamDetails, error) {
	return service.TeamDetails{}, nil
}

func (s *authzTeamStub) UpdateStrength(ctx context.Context, teamID int64, attackPower, defensePower float64) (service.TeamDetails, error) {
	actor, err := service.ActorFromContext(ctx)
	if err != nil {
		return service.TeamDetails{}, err
	}
	if err := service.AuthorizeTeamUpdate(actor, teamID); err != nil {
		return service.TeamDetails{}, err
	}
	return service.TeamDetails{
		Team: domain.Team{
			ID: teamID,
			Strength: domain.TeamStrength{
				AttackPower:  attackPower,
				DefensePower: defensePower,
			},
		},
	}, nil
}

var _ service.TeamService = (*authzTeamStub)(nil)

func mustAuthzBcryptHash(t *testing.T, password string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	return string(hash)
}
