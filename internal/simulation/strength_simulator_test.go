package simulation

import (
	"context"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

func TestStrengthSimulator_NonNegativeGoals(t *testing.T) {
	sim := NewStrengthSimulator()
	home := domain.Team{ID: 1, Name: "Home", Strength: domain.TeamStrength{AttackPower: 80, DefensePower: 70}}
	away := domain.Team{ID: 2, Name: "Away", Strength: domain.TeamStrength{AttackPower: 70, DefensePower: 80}}

	for seed := int64(1); seed <= 100; seed++ {
		score := sim.Simulate(context.Background(), home, away, seed)
		if score.HomeGoals < 0 || score.AwayGoals < 0 {
			t.Fatalf("seed %d: negative goals %+v", seed, score)
		}
	}
}

func TestStrengthSimulator_DeterministicWithSeed(t *testing.T) {
	sim := NewStrengthSimulator()
	home := domain.Team{ID: 1, Strength: domain.TeamStrength{AttackPower: 85, DefensePower: 75}}
	away := domain.Team{ID: 2, Strength: domain.TeamStrength{AttackPower: 75, DefensePower: 75}}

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
			AttackPower:  95,
			DefensePower: 68,
		},
	}
	weak := domain.Team{
		ID:   2,
		Name: "Weak",
		Strength: domain.TeamStrength{
			AttackPower:  55,
			DefensePower: 85,
		},
	}

	var strongGoals, weakGoals, strongWins int
	const runs = 500
	for i := int64(0); i < runs; i++ {
		score := sim.Simulate(context.Background(), strong, weak, i+1)
		strongGoals += score.HomeGoals
		weakGoals += score.AwayGoals
		if score.HomeGoals > score.AwayGoals {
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

func TestStrengthSimulator_HigherAttackScoresMore(t *testing.T) {
	sim := NewStrengthSimulator()
	lowAttack := domain.Team{ID: 1, Strength: domain.TeamStrength{AttackPower: 50, DefensePower: 75}}
	highAttack := domain.Team{ID: 2, Strength: domain.TeamStrength{AttackPower: 90, DefensePower: 75}}
	opponent := domain.Team{ID: 3, Strength: domain.TeamStrength{AttackPower: 75, DefensePower: 75}}

	var lowGoals, highGoals int
	const runs = 300
	for i := int64(0); i < runs; i++ {
		lowGoals += sim.Simulate(context.Background(), lowAttack, opponent, i+1).HomeGoals
		highGoals += sim.Simulate(context.Background(), highAttack, opponent, i+1000).HomeGoals
	}
	if highGoals <= lowGoals {
		t.Fatalf("higher attack_power should score more: %d vs %d", highGoals, lowGoals)
	}
}

func TestStrengthSimulator_HigherDefenseConcedesLess(t *testing.T) {
	sim := NewStrengthSimulator()
	lowDefense := domain.Team{ID: 1, Strength: domain.TeamStrength{AttackPower: 75, DefensePower: 50}}
	highDefense := domain.Team{ID: 2, Strength: domain.TeamStrength{AttackPower: 75, DefensePower: 90}}
	attacker := domain.Team{ID: 3, Strength: domain.TeamStrength{AttackPower: 85, DefensePower: 75}}

	var lowDefenseConceded, highDefenseConceded int
	const runs = 300
	for i := int64(0); i < runs; i++ {
		lowDefenseConceded += sim.Simulate(context.Background(), attacker, lowDefense, i+1).HomeGoals
		highDefenseConceded += sim.Simulate(context.Background(), attacker, highDefense, i+1000).HomeGoals
	}
	if highDefenseConceded >= lowDefenseConceded {
		t.Fatalf("higher defense_power should concede less: %d vs %d", highDefenseConceded, lowDefenseConceded)
	}
}
