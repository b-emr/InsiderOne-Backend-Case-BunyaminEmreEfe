package service

import (
	"context"
	"errors"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/authcontext"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
)

type stubLeagueTable struct {
	table []domain.Standing
	err   error
}

func (s *stubLeagueTable) Reset(context.Context) error { return nil }

func (s *stubLeagueTable) Table(context.Context) ([]domain.Standing, error) {
	return s.table, s.err
}

func (s *stubLeagueTable) PlayNextWeek(context.Context) ([]domain.Match, error) {
	return nil, nil
}

func (s *stubLeagueTable) PlayAll(context.Context) ([]domain.Match, error) {
	return nil, nil
}

func (s *stubLeagueTable) State(context.Context) (domain.LeagueState, error) {
	return domain.LeagueState{}, nil
}

var _ LeagueService = (*stubLeagueTable)(nil)

type stubMatchList struct {
	matches []domain.Match
	err     error
}

func (s *stubMatchList) List(context.Context) ([]domain.Match, error) {
	return s.matches, s.err
}

func (s *stubMatchList) ListByWeek(context.Context, int) ([]domain.Match, error) {
	return nil, nil
}

func (s *stubMatchList) UpdateResult(context.Context, int64, domain.Score) (domain.Match, error) {
	return domain.Match{}, nil
}

func (s *stubMatchList) Weeks(context.Context) ([]int, error) {
	return nil, nil
}

var _ MatchService = (*stubMatchList)(nil)

func TestTeamService_GetDetails(t *testing.T) {
	teams := testTeams()
	hg, ag := 2, 1
	matches := []domain.Match{
		{ID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2, HomeGoals: &hg, AwayGoals: &ag, Status: domain.MatchStatusPlayed, HomeTeamName: "Arsenal", AwayTeamName: "Chelsea"},
		{ID: 2, Week: 1, HomeTeamID: 3, AwayTeamID: 4, Status: domain.MatchStatusScheduled, HomeTeamName: "Liverpool", AwayTeamName: "Manchester City"},
		{ID: 3, Week: 2, HomeTeamID: 1, AwayTeamID: 3, Status: domain.MatchStatusScheduled, HomeTeamName: "Arsenal", AwayTeamName: "Liverpool"},
	}

	svc := NewTeamService(
		&fakeTeamRepo{teams: teams},
		&stubLeagueTable{table: domain.CalculateStandings(teams, matches)},
		&stubMatchList{matches: matches},
	)

	details, err := svc.GetDetails(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetDetails: %v", err)
	}
	if details.Team.ID != 1 || details.Team.Name != "Arsenal" {
		t.Fatalf("team = %+v", details.Team)
	}
	if details.Team.Strength.AttackPower == 0 {
		t.Fatal("expected attack_power rating")
	}
	if details.Standing.TeamID != 1 || details.Standing.Played != 1 || details.Standing.Points != 3 {
		t.Fatalf("standing = %+v", details.Standing)
	}
	if len(details.Matches) != 2 {
		t.Fatalf("expected 2 team matches, got %d", len(details.Matches))
	}
}

func TestTeamService_GetDetails_MissingTeam(t *testing.T) {
	svc := NewTeamService(
		&fakeTeamRepo{teams: testTeams()},
		&stubLeagueTable{table: domain.CalculateStandings(testTeams(), nil)},
		&stubMatchList{},
	)

	_, err := svc.GetDetails(context.Background(), 99)
	if !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestTeamService_GetDetails_InvalidID(t *testing.T) {
	svc := NewTeamService(&fakeTeamRepo{teams: testTeams()}, &stubLeagueTable{}, &stubMatchList{})

	_, err := svc.GetDetails(context.Background(), 0)
	if !errors.Is(err, ErrInvalidTeamID) {
		t.Fatalf("expected ErrInvalidTeamID, got %v", err)
	}
}

func TestTeamService_UpdateStrength_Success(t *testing.T) {
	teams := testTeams()
	svc := NewTeamService(
		&fakeTeamRepo{teams: teams},
		&stubLeagueTable{table: domain.CalculateStandings(teams, nil)},
		&stubMatchList{},
	)

	ctx := authcontext.WithUser(context.Background(), domain.User{Role: domain.RoleSuperAdmin})
	details, err := svc.UpdateStrength(ctx, 1, 88, 72)
	if err != nil {
		t.Fatalf("UpdateStrength: %v", err)
	}
	if details.Team.Strength.AttackPower != 88 || details.Team.Strength.DefensePower != 72 {
		t.Fatalf("team strength = %+v", details.Team.Strength)
	}
}

func TestTeamService_UpdateStrength_InvalidAttackPower(t *testing.T) {
	svc := NewTeamService(&fakeTeamRepo{teams: testTeams()}, &stubLeagueTable{}, &stubMatchList{})

	ctx := authcontext.WithUser(context.Background(), domain.User{Role: domain.RoleSuperAdmin})
	_, err := svc.UpdateStrength(ctx, 1, 0, 50)
	if !errors.Is(err, ErrInvalidAttackPower) {
		t.Fatalf("expected ErrInvalidAttackPower, got %v", err)
	}
}

func TestTeamService_UpdateStrength_InvalidDefensePower(t *testing.T) {
	svc := NewTeamService(&fakeTeamRepo{teams: testTeams()}, &stubLeagueTable{}, &stubMatchList{})

	ctx := authcontext.WithUser(context.Background(), domain.User{Role: domain.RoleSuperAdmin})
	_, err := svc.UpdateStrength(ctx, 1, 50, 101)
	if !errors.Is(err, ErrInvalidDefensePower) {
		t.Fatalf("expected ErrInvalidDefensePower, got %v", err)
	}
}
