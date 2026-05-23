package simulation

import (
	"context"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

func TestStrengthSimulator_NonNegativeGoals(t *testing.T) {
	sim := NewStrengthSimulator()
	home := domain.Team{ID: 1, Name: "Home", Strength: domain.TeamStrength{Attack: 1.1, Defense: 0.9}}
	away := domain.Team{ID: 2, Name: "Away", Strength: domain.TeamStrength{Attack: 0.9, Defense: 1.1}}

	for seed := int64(1); seed <= 100; seed++ {
		score := sim.Simulate(context.Background(), home, away, seed)
		if score.HomeGoals < 0 || score.AwayGoals < 0 {
			t.Fatalf("seed %d: negative goals %+v", seed, score)
		}
	}
}

func TestStrengthSimulator_DeterministicWithSeed(t *testing.T) {
	sim := NewStrengthSimulator()
	home := domain.Team{ID: 1, Strength: domain.TeamStrength{Attack: 1.2, Defense: 1.0}}
	away := domain.Team{ID: 2, Strength: domain.TeamStrength{Attack: 1.0, Defense: 1.0}}

	const seed int64 = 4242
	first := sim.Simulate(context.Background(), home, away, seed)
	second := sim.Simulate(context.Background(), home, away, seed)

	if first != second {
		t.Fatalf("expected identical scores, got %+v and %+v", first, second)
	}
}

func TestStrengthSimulator_StrongerTeamBetterAggregate(t *testing.T) {
	sim := NewStrengthSimulator()
	strong := domain.Team{
		ID:   1,
		Name: "Strong",
		Strength: domain.TeamStrength{
			Attack:  1.4,
			Defense: 0.85,
		},
	}
	weak := domain.Team{
		ID:   2,
		Name: "Weak",
		Strength: domain.TeamStrength{
			Attack:  0.75,
			Defense: 1.2,
		},
	}

	var strongGoals, weakGoals, strongWins int
	const runs = 500
	for i := int64(0); i < runs; i++ {
		score := sim.Simulate(context.Background(), strong, weak, i+1)
		strongGoals += score.HomeGoals
		weakGoals += score.AwayGoals
		switch {
		case score.HomeGoals > score.AwayGoals:
			strongWins++
		}
	}

	if strongGoals <= weakGoals {
		t.Fatalf("strong team goals %d should exceed weak team goals %d", strongGoals, weakGoals)
	}
	if strongWins < runs/3 {
		t.Fatalf("strong team wins %d too low over %d runs", strongWins, runs)
	}
}
