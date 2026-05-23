package service

import (
	"context"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

func TestLeagueService_Reset_InitialLeagueState(t *testing.T) {
	teams := testTeams()
	matchRepo := &fakeMatchRepo{matches: make([]domain.Match, domain.TotalMatches)}
	leagueRepo := &fakeLeagueRepo{
		state: domain.LeagueState{CurrentWeek: 6, CompletedWeeks: 6, IsComplete: true},
	}

	svc := NewLeagueService(&fakeTeamRepo{teams: teams}, matchRepo, leagueRepo, &fakeSimulator{}, 1)
	if err := svc.Reset(context.Background()); err != nil {
		t.Fatalf("Reset: %v", err)
	}

	state, err := svc.State(context.Background())
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if state.CurrentWeek != 0 || state.CompletedWeeks != 0 || state.IsComplete {
		t.Fatalf("expected initial state, got %+v", state)
	}
}

func TestLeagueService_Reset_PredictionsUnavailableBeforeWeek4(t *testing.T) {
	teams := testTeams()
	matches := make([]domain.Match, domain.TotalMatches)
	for i := range matches {
		matches[i] = domain.Match{
			ID:         int64(i + 1),
			Week:       i/domain.MatchesPerWeek + 1,
			HomeTeamID: 1,
			AwayTeamID: 2,
			Status:     domain.MatchStatusScheduled,
		}
	}

	leagueSvc := NewLeagueService(
		&fakeTeamRepo{teams: teams},
		&fakeMatchRepo{matches: matches},
		&fakeLeagueRepo{state: domain.LeagueState{CurrentWeek: 5, CompletedWeeks: 5}},
		&fakeSimulator{},
		1,
	)
	if err := leagueSvc.Reset(context.Background()); err != nil {
		t.Fatalf("Reset: %v", err)
	}

	composer := NewLeagueUIComposer(
		leagueSvc,
		NewMatchService(&fakeMatchRepo{matches: matches}, &fakeTeamRepo{teams: teams}, &fakeLeagueRepo{}),
		&stubPredictionService{},
	)

	agg, err := composer.AggregateState(context.Background())
	if err != nil {
		t.Fatalf("AggregateState: %v", err)
	}
	if agg.CurrentWeek != 0 {
		t.Fatalf("expected week 0, got %d", agg.CurrentWeek)
	}
	if agg.PredictionsAvailable {
		t.Fatal("predictions should be unavailable after reset")
	}
	if len(agg.CurrentWeekMatches) != 0 {
		t.Fatalf("expected no matches, got %d", len(agg.CurrentWeekMatches))
	}
}

func TestLeagueService_Reset_ReplacesInvalidLegacySchedule(t *testing.T) {
	teams := testTeams()
	var invalid []domain.Match
	id := int64(1)
	for week := 1; week <= 4; week++ {
		for _, p := range [][2]int64{{1, 2}, {1, 3}, {2, 4}} {
			invalid = append(invalid, domain.Match{
				ID: id, Week: week, HomeTeamID: p[0], AwayTeamID: p[1],
				Status: domain.MatchStatusScheduled,
			})
			id++
		}
	}

	matchRepo := &fakeMatchRepo{matches: invalid}
	replaced := false
	leagueRepo := &fakeLeagueRepo{
		replaceFn: func(_ []domain.Team, seed int64) error {
			replaced = true
			matchRepo.matches = scheduledFixturesFromSeed(t, seed)
			return nil
		},
	}

	svc := NewLeagueService(&fakeTeamRepo{teams: teams}, matchRepo, leagueRepo, &fakeSimulator{}, 42)
	if err := svc.Reset(context.Background()); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	if !replaced {
		t.Fatal("expected ReplaceFixtures for invalid legacy schedule")
	}
	if err := domain.ValidateStoredFixtures(teams, matchRepo.matches); err != nil {
		t.Fatalf("fixtures after reset: %v", err)
	}
}
