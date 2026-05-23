package service

import (
	"context"
	"errors"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

type stubLeagueService struct {
	state     domain.LeagueState
	standings []domain.Standing
}

func (s *stubLeagueService) Reset(context.Context) error { return nil }
func (s *stubLeagueService) PlayNextWeek(context.Context) ([]domain.Match, error) {
	return nil, nil
}
func (s *stubLeagueService) PlayAll(context.Context) ([]domain.Match, error) { return nil, nil }
func (s *stubLeagueService) State(context.Context) (domain.LeagueState, error) {
	return s.state, nil
}
func (s *stubLeagueService) Table(context.Context) ([]domain.Standing, error) {
	return s.standings, nil
}

type stubMatchService struct {
	byWeek map[int][]domain.Match
}

func (s *stubMatchService) List(context.Context) ([]domain.Match, error) { return nil, nil }
func (s *stubMatchService) Weeks(context.Context) ([]int, error)         { return nil, nil }
func (s *stubMatchService) GetByID(context.Context, int64) (domain.Match, error) {
	return domain.Match{}, nil
}
func (s *stubMatchService) UpdateResult(context.Context, int64, domain.Score) (domain.Match, error) {
	return domain.Match{}, nil
}
func (s *stubMatchService) ListByWeek(_ context.Context, week int) ([]domain.Match, error) {
	return s.byWeek[week], nil
}

type stubPredictionService struct {
	predictions []domain.ChampionshipPrediction
	err         error
}

func (s *stubPredictionService) Championship(context.Context) ([]domain.ChampionshipPrediction, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.predictions, nil
}

func TestLeagueUIComposer_WeekZero(t *testing.T) {
	composer := NewLeagueUIComposer(
		&stubLeagueService{
			state: domain.LeagueState{CurrentWeek: domain.InitialWeek, CompletedWeeks: 0, IsComplete: false},
			standings: []domain.Standing{
				{TeamID: 1, TeamName: "Arsenal", Rank: 1, Points: 0, Played: 0},
			},
		},
		&stubMatchService{byWeek: map[int][]domain.Match{}},
		&stubPredictionService{},
	)

	agg, err := composer.AggregateState(context.Background())
	if err != nil {
		t.Fatalf("AggregateState: %v", err)
	}
	if agg.CurrentWeek != 0 || len(agg.CurrentWeekMatches) != 0 {
		t.Fatalf("week zero aggregate: week=%d matches=%d", agg.CurrentWeek, len(agg.CurrentWeekMatches))
	}
	if agg.PredictionsAvailable {
		t.Fatal("predictions should not be available at week 0")
	}
}

func TestLeagueUIComposer_BeforeWeek4(t *testing.T) {
	composer := NewLeagueUIComposer(
		&stubLeagueService{
			state: domain.LeagueState{CurrentWeek: 3, CompletedWeeks: 3, IsComplete: false},
			standings: []domain.Standing{
				{TeamID: 1, TeamName: "Arsenal", Rank: 1, Points: 6},
			},
		},
		&stubMatchService{byWeek: map[int][]domain.Match{
			3: {{ID: 1, Week: 3, HomeTeamID: 1, AwayTeamID: 2}, {ID: 2, Week: 3, HomeTeamID: 3, AwayTeamID: 4}},
		}},
		&stubPredictionService{},
	)

	agg, err := composer.AggregateState(context.Background())
	if err != nil {
		t.Fatalf("AggregateState: %v", err)
	}
	if agg.PredictionsAvailable {
		t.Fatal("predictions should not be available before week 4")
	}
	if agg.CurrentWeek != 3 || len(agg.CurrentWeekMatches) != 2 {
		t.Fatalf("unexpected aggregate: week=%d matches=%d", agg.CurrentWeek, len(agg.CurrentWeekMatches))
	}
}

func TestLeagueUIComposer_PredictionsAfterWeek4(t *testing.T) {
	preds := []domain.ChampionshipPrediction{
		{TeamID: 1, TeamName: "Arsenal", Percentage: 60},
		{TeamID: 2, TeamName: "Chelsea", Percentage: 40},
	}
	composer := NewLeagueUIComposer(
		&stubLeagueService{
			state: domain.LeagueState{CurrentWeek: 4, CompletedWeeks: 4, IsComplete: false},
			standings: []domain.Standing{
				{TeamID: 1, TeamName: "Arsenal", Rank: 1},
			},
		},
		&stubMatchService{byWeek: map[int][]domain.Match{
			4: {{ID: 2, Week: 4}, {ID: 3, Week: 4}},
		}},
		&stubPredictionService{predictions: preds},
	)

	agg, err := composer.AggregateState(context.Background())
	if err != nil {
		t.Fatalf("AggregateState: %v", err)
	}
	if !agg.PredictionsAvailable || len(agg.Predictions) != 2 {
		t.Fatalf("predictions: available=%v len=%d", agg.PredictionsAvailable, len(agg.Predictions))
	}
	if agg.Champion != nil {
		t.Fatal("champion should be nil while season ongoing")
	}
}

func TestLeagueUIComposer_FinishedWithChampion(t *testing.T) {
	composer := NewLeagueUIComposer(
		&stubLeagueService{
			state: domain.LeagueState{CurrentWeek: 6, CompletedWeeks: 6, IsComplete: true},
			standings: []domain.Standing{
				{TeamID: 1, TeamName: "Arsenal", Rank: 1, Points: 12},
				{TeamID: 2, TeamName: "Chelsea", Rank: 2, Points: 9},
			},
		},
		&stubMatchService{byWeek: map[int][]domain.Match{
			6: {{ID: 3, Week: 6}, {ID: 4, Week: 6}},
		}},
		&stubPredictionService{
			predictions: []domain.ChampionshipPrediction{
				{TeamID: 1, TeamName: "Arsenal", Percentage: 100},
			},
		},
	)

	agg, err := composer.AggregateState(context.Background())
	if err != nil {
		t.Fatalf("AggregateState: %v", err)
	}
	if !agg.IsFinished {
		t.Fatal("expected finished league")
	}
	if agg.Champion == nil || agg.Champion.TeamName != "Arsenal" {
		t.Fatalf("champion: %+v", agg.Champion)
	}
	if len(agg.CurrentWeekMatches) != 2 || agg.CurrentWeekMatches[0].Week != 6 {
		t.Fatalf("finished league should show week 6 matches, got %+v", agg.CurrentWeekMatches)
	}
}

func TestLeagueUIComposer_PredictionServiceError(t *testing.T) {
	composer := NewLeagueUIComposer(
		&stubLeagueService{
			state:     domain.LeagueState{CurrentWeek: 4, CompletedWeeks: 4},
			standings: []domain.Standing{{TeamID: 1, TeamName: "A", Rank: 1}},
		},
		&stubMatchService{byWeek: map[int][]domain.Match{4: {{}, {}}}},
		&stubPredictionService{err: errors.New("simulation failed")},
	)

	_, err := composer.AggregateState(context.Background())
	if err == nil {
		t.Fatal("expected error from prediction service")
	}
}
