package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
	"github.com/go-chi/chi/v5"
)

type stubTeamService struct {
	details service.TeamDetails
	err     error
}

func (s *stubTeamService) GetDetails(context.Context, int64) (service.TeamDetails, error) {
	return s.details, s.err
}

var _ service.TeamService = (*stubTeamService)(nil)

func TestTeamHandler_GetByID_Success(t *testing.T) {
	hg, ag := 1, 0
	teamSvc := &stubTeamService{
		details: service.TeamDetails{
			Team: domain.Team{
				ID: 1, Name: "Arsenal",
				Strength: domain.TeamStrength{Attack: 1.1, Defense: 0.95},
			},
			Standing: domain.Standing{TeamID: 1, TeamName: "Arsenal", Rank: 1, Points: 3},
			Matches: []domain.Match{
				{ID: 10, Week: 1, HomeTeamID: 1, AwayTeamID: 2, HomeGoals: &hg, AwayGoals: &ag, Status: domain.MatchStatusPlayed},
			},
		},
	}
	h := TeamHandler{team: teamSvc}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/teams/1", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "1")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.GetByID(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["id"] != float64(1) || body["name"] != "Arsenal" {
		t.Fatalf("body = %+v", body)
	}
	standing, ok := body["standing"].(map[string]any)
	if !ok || standing["team_id"] != float64(1) {
		t.Fatalf("standing = %+v", body["standing"])
	}
}

func TestTeamHandler_GetByID_NotFound(t *testing.T) {
	h := TeamHandler{team: &stubTeamService{err: repository.ErrNotFound}}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/teams/99", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "99")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.GetByID(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestTeamHandler_GetByID_InvalidID(t *testing.T) {
	h := TeamHandler{team: &stubTeamService{}}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/teams/abc", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "abc")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()

	h.GetByID(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}
