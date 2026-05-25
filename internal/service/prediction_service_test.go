package service

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/simulation"
)

func TestPredictionService_BeforeWeek4(t *testing.T) {
	svc := NewPredictionService(
		&fakeTeamRepo{teams: []domain.Team{{ID: 1, Name: "A"}}},
		&fakeMatchRepo{},
		&fakeLeagueRepo{state: domain.LeagueState{CompletedWeeks: 3, CurrentWeek: 3}},
		simulation.NewStrengthSimulator(),
		100,
		1,
	)

	_, err := svc.Championship(context.Background())
	if !errors.Is(err, domain.ErrPredictionsNotAvailable) {
		t.Fatalf("expected ErrPredictionsNotAvailable, got %v", err)
	}
}

func TestPredictionService_ProbabilitiesSumTo100(t *testing.T) {
	teams := []domain.Team{
		{ID: 1, Name: "Arsenal", Strength: domain.TeamStrength{AttackPower: 85, DefensePower: 75}},
		{ID: 2, Name: "Chelsea", Strength: domain.TeamStrength{AttackPower: 75, DefensePower: 75}},
		{ID: 3, Name: "Liverpool", Strength: domain.TeamStrength{AttackPower: 75, DefensePower: 75}},
		{ID: 4, Name: "Manchester City", Strength: domain.TeamStrength{AttackPower: 75, DefensePower: 75}},
	}
	matches := []domain.Match{
		{ID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2, Status: domain.MatchStatusPlayed, HomeGoals: intPtr(1), AwayGoals: intPtr(0)},
		{ID: 2, Week: 4, HomeTeamID: 1, AwayTeamID: 3, Status: domain.MatchStatusScheduled},
	}

	svc := NewPredictionService(
		&fakeTeamRepo{teams: teams},
		&fakeMatchRepo{matches: matches},
		&fakeLeagueRepo{state: domain.LeagueState{CompletedWeeks: 4, CurrentWeek: 4}},
		simulation.NewStrengthSimulator(),
		2000,
		99,
	)

	preds, err := svc.Championship(context.Background())
	if err != nil {
		t.Fatalf("Championship: %v", err)
	}

	var sum float64
	for _, p := range preds {
		sum += p.Percentage
	}
	if math.Abs(sum-100) > 0.05 {
		t.Fatalf("probabilities sum to %.4f, want ~100", sum)
	}
}

func TestPredictionService_LeaderHasHigherProbability(t *testing.T) {
	strong := domain.Team{
		ID: 1, Name: "Strong",
		Strength: domain.TeamStrength{AttackPower: 92, DefensePower: 68},
	}
	weak := domain.Team{
		ID: 2, Name: "Weak",
		Strength: domain.TeamStrength{AttackPower: 55, DefensePower: 88},
	}
	mid := domain.Team{
		ID: 3, Name: "Mid",
		Strength: domain.TeamStrength{AttackPower: 75, DefensePower: 75},
	}
	other := domain.Team{
		ID: 4, Name: "Other",
		Strength: domain.TeamStrength{AttackPower: 70, DefensePower: 75},
	}
	teams := []domain.Team{strong, weak, mid, other}

	matches := []domain.Match{
		{ID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2, Status: domain.MatchStatusPlayed, HomeGoals: intPtr(3), AwayGoals: intPtr(0)},
		{ID: 2, Week: 2, HomeTeamID: 1, AwayTeamID: 3, Status: domain.MatchStatusPlayed, HomeGoals: intPtr(2), AwayGoals: intPtr(0)},
		{ID: 3, Week: 3, HomeTeamID: 4, AwayTeamID: 1, Status: domain.MatchStatusPlayed, HomeGoals: intPtr(0), AwayGoals: intPtr(2)},
		{ID: 4, Week: 4, HomeTeamID: 1, AwayTeamID: 2, Status: domain.MatchStatusScheduled},
		{ID: 5, Week: 4, HomeTeamID: 3, AwayTeamID: 4, Status: domain.MatchStatusScheduled},
	}

	svc := NewPredictionService(
		&fakeTeamRepo{teams: teams},
		&fakeMatchRepo{matches: matches},
		&fakeLeagueRepo{state: domain.LeagueState{CompletedWeeks: 4, CurrentWeek: 4}},
		simulation.NewStrengthSimulator(),
		5000,
		7,
	)

	preds, err := svc.Championship(context.Background())
	if err != nil {
		t.Fatalf("Championship: %v", err)
	}

	byName := make(map[string]float64)
	for _, p := range preds {
		byName[p.TeamName] = p.Percentage
	}
	if byName["Strong"] <= byName["Weak"] {
		t.Fatalf("strong %.2f should exceed weak %.2f: %+v", byName["Strong"], byName["Weak"], preds)
	}
	if byName["Strong"] <= byName["Other"] {
		t.Fatalf("leader strong %.2f should exceed other %.2f", byName["Strong"], byName["Other"])
	}
}

func TestPredictionService_Deterministic(t *testing.T) {
	teams := []domain.Team{
		{ID: 1, Name: "A", Strength: domain.TeamStrength{AttackPower: 82, DefensePower: 75}},
		{ID: 2, Name: "B", Strength: domain.TeamStrength{AttackPower: 75, DefensePower: 75}},
	}
	matches := []domain.Match{
		{ID: 10, Week: 4, HomeTeamID: 1, AwayTeamID: 2, Status: domain.MatchStatusScheduled},
	}

	newSvc := func() *PredictionServiceImpl {
		return NewPredictionService(
			&fakeTeamRepo{teams: teams},
			&fakeMatchRepo{matches: matches},
			&fakeLeagueRepo{state: domain.LeagueState{CompletedWeeks: 4, CurrentWeek: 4}},
			simulation.NewStrengthSimulator(),
			500,
			12345,
		)
	}

	first, err := newSvc().Championship(context.Background())
	if err != nil {
		t.Fatalf("first run: %v", err)
	}
	second, err := newSvc().Championship(context.Background())
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("non-deterministic at %d: %+v vs %+v", i, first[i], second[i])
		}
	}
}

func intPtr(v int) *int { return &v }
