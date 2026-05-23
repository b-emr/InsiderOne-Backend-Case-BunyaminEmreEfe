package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
)

type stubLeagueReset struct {
	called bool
	err    error
}

func (s *stubLeagueReset) Reset(context.Context) error {
	s.called = true
	return s.err
}

func (s *stubLeagueReset) Table(context.Context) ([]domain.Standing, error) {
	return nil, nil
}

func (s *stubLeagueReset) PlayNextWeek(context.Context) ([]domain.Match, error) {
	return nil, nil
}

func (s *stubLeagueReset) PlayAll(context.Context) ([]domain.Match, error) {
	return nil, nil
}

func (s *stubLeagueReset) State(context.Context) (domain.LeagueState, error) {
	return domain.LeagueState{}, nil
}

var _ service.LeagueService = (*stubLeagueReset)(nil)

func TestLeagueHandler_Reset(t *testing.T) {
	league := &stubLeagueReset{}
	h := LeagueHandler{league: league}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/league/reset", nil)
	rec := httptest.NewRecorder()

	h.Reset(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !league.called {
		t.Fatal("expected league Reset to be called")
	}
}
