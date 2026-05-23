package service

import (
	"context"
	"errors"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

func scheduledFixturesFromSeed(t *testing.T, seed int64) []domain.Match {
	t.Helper()
	teams := testTeams()
	fixtures, err := domain.GenerateSchedule(teams, seed)
	if err != nil {
		t.Fatalf("GenerateSchedule: %v", err)
	}
	if err := domain.ValidateSchedule(fixtures); err != nil {
		t.Fatalf("ValidateSchedule: %v", err)
	}

	matches := make([]domain.Match, len(fixtures))
	for i, fx := range fixtures {
		matches[i] = domain.Match{
			ID:         int64(i + 1),
			Week:       fx.Week,
			HomeTeamID: fx.HomeTeamID,
			AwayTeamID: fx.AwayTeamID,
			Status:     domain.MatchStatusScheduled,
		}
	}
	return matches
}

func TestLeagueService_WeekProgression(t *testing.T) {
	teams := testTeams()
	matchRepo := &fakeMatchRepo{matches: scheduledFixturesFromSeed(t, 42)}
	leagueRepo := &fakeLeagueRepo{state: domain.LeagueState{CurrentWeek: domain.InitialWeek}}

	svc := NewLeagueService(&fakeTeamRepo{teams: teams}, matchRepo, leagueRepo, &fakeSimulator{}, 42)

	if len(matchRepo.matches) != domain.TotalMatches {
		t.Fatalf("expected %d fixtures, got %d", domain.TotalMatches, len(matchRepo.matches))
	}

	for week := 1; week <= domain.TotalWeeks; week++ {
		played, err := svc.PlayNextWeek(context.Background())
		if err != nil {
			t.Fatalf("PlayNextWeek week %d: %v", week, err)
		}
		if len(played) != domain.MatchesPerWeek {
			t.Fatalf("week %d: played %d matches, want %d", week, len(played), domain.MatchesPerWeek)
		}
		for _, m := range played {
			if m.Week != week || !m.IsPlayed() {
				t.Fatalf("unexpected match: %+v", m)
			}
		}
		if leagueRepo.state.CurrentWeek != week {
			t.Fatalf("after week %d: current_week=%d", week, leagueRepo.state.CurrentWeek)
		}
		if leagueRepo.state.IsComplete && week < domain.TotalWeeks {
			t.Fatalf("season finished early at week %d", week)
		}
	}

	if !leagueRepo.state.IsComplete || leagueRepo.state.CurrentWeek != domain.TotalWeeks {
		t.Fatalf("final state: %+v", leagueRepo.state)
	}

	_, err := svc.PlayNextWeek(context.Background())
	if !errors.Is(err, ErrNoUnplayedWeeks) {
		t.Fatalf("expected ErrNoUnplayedWeeks after week 6, got %v", err)
	}
}

func TestLeagueService_ResetWeekZeroAggregate(t *testing.T) {
	teams := testTeams()
	matchRepo := &fakeMatchRepo{matches: scheduledFixturesFromSeed(t, 7)}
	leagueRepo := &fakeLeagueRepo{state: domain.LeagueState{CurrentWeek: 3, CompletedWeeks: 3}}

	svc := NewLeagueService(&fakeTeamRepo{teams: teams}, matchRepo, leagueRepo, &fakeSimulator{}, 7)
	if err := svc.Reset(context.Background()); err != nil {
		t.Fatalf("Reset: %v", err)
	}

	state, err := svc.State(context.Background())
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if state.CurrentWeek != 0 {
		t.Fatalf("current_week = %d", state.CurrentWeek)
	}

	composer := NewLeagueUIComposer(
		svc,
		NewMatchService(matchRepo, &fakeTeamRepo{teams: teams}, leagueRepo),
		&stubPredictionService{},
	)
	agg, err := composer.AggregateState(context.Background())
	if err != nil {
		t.Fatalf("AggregateState: %v", err)
	}
	if agg.CurrentWeek != 0 || len(agg.CurrentWeekMatches) != 0 {
		t.Fatalf("aggregate after reset: week=%d matches=%d", agg.CurrentWeek, len(agg.CurrentWeekMatches))
	}
	if agg.PredictionsAvailable {
		t.Fatal("predictions should be unavailable at week 0")
	}
}

func TestLeagueService_PredictionsAtWeek4(t *testing.T) {
	teams := testTeams()
	matchRepo := &fakeMatchRepo{matches: scheduledFixturesFromSeed(t, 11)}
	leagueRepo := &fakeLeagueRepo{}

	svc := NewLeagueService(&fakeTeamRepo{teams: teams}, matchRepo, leagueRepo, &fakeSimulator{}, 11)
	for i := 0; i < 4; i++ {
		if _, err := svc.PlayNextWeek(context.Background()); err != nil {
			t.Fatalf("PlayNextWeek %d: %v", i+1, err)
		}
	}

	if leagueRepo.state.CurrentWeek != 4 {
		t.Fatalf("current_week = %d", leagueRepo.state.CurrentWeek)
	}

	preds := []domain.ChampionshipPrediction{
		{TeamID: 1, TeamName: "Arsenal", Percentage: 55},
		{TeamID: 2, TeamName: "Chelsea", Percentage: 45},
	}
	composer := NewLeagueUIComposer(
		svc,
		NewMatchService(matchRepo, &fakeTeamRepo{teams: teams}, leagueRepo),
		&stubPredictionService{predictions: preds},
	)
	agg, err := composer.AggregateState(context.Background())
	if err != nil {
		t.Fatalf("AggregateState: %v", err)
	}
	if !agg.PredictionsAvailable || len(agg.Predictions) != 2 {
		t.Fatalf("predictions at week 4: available=%v len=%d", agg.PredictionsAvailable, len(agg.Predictions))
	}
	if len(agg.CurrentWeekMatches) != domain.MatchesPerWeek {
		t.Fatalf("week 4 matches = %d", len(agg.CurrentWeekMatches))
	}
}

func TestLeagueService_PredictionsUnavailableAtWeek3(t *testing.T) {
	teams := testTeams()
	matchRepo := &fakeMatchRepo{matches: scheduledFixturesFromSeed(t, 13)}
	leagueRepo := &fakeLeagueRepo{}

	svc := NewLeagueService(&fakeTeamRepo{teams: teams}, matchRepo, leagueRepo, &fakeSimulator{}, 13)
	for i := 0; i < 3; i++ {
		if _, err := svc.PlayNextWeek(context.Background()); err != nil {
			t.Fatalf("PlayNextWeek: %v", err)
		}
	}

	composer := NewLeagueUIComposer(
		svc,
		NewMatchService(matchRepo, &fakeTeamRepo{teams: teams}, leagueRepo),
		&stubPredictionService{predictions: []domain.ChampionshipPrediction{{TeamName: "A", Percentage: 100}}},
	)
	agg, err := composer.AggregateState(context.Background())
	if err != nil {
		t.Fatalf("AggregateState: %v", err)
	}
	if agg.PredictionsAvailable {
		t.Fatal("predictions should not be available at week 3")
	}
}

func TestLeagueService_PlayAllStopsAtWeek6(t *testing.T) {
	teams := testTeams()
	matchRepo := &fakeMatchRepo{matches: scheduledFixturesFromSeed(t, 19)}
	leagueRepo := &fakeLeagueRepo{}

	svc := NewLeagueService(&fakeTeamRepo{teams: teams}, matchRepo, leagueRepo, &fakeSimulator{}, 19)
	played, err := svc.PlayAll(context.Background())
	if err != nil {
		t.Fatalf("PlayAll: %v", err)
	}
	if len(played) != domain.TotalMatches {
		t.Fatalf("played %d matches, want %d", len(played), domain.TotalMatches)
	}
	if !leagueRepo.state.IsComplete || leagueRepo.state.CurrentWeek != domain.TotalWeeks {
		t.Fatalf("final state: %+v", leagueRepo.state)
	}
}
