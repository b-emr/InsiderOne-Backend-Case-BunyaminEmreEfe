package simulation

import (
	"context"
	"math"
	"math/rand"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

const (
	defaultHomeAdvantage = 1.08
	defaultGoalScale     = 1.35
	powerReference       = 50.0
)

// StrengthSimulator generates goals from team attack/defense power ratings.
type StrengthSimulator struct {
	HomeAdvantage float64
	GoalScale     float64
}

// NewStrengthSimulator returns a simulator with default home advantage and goal scaling.
func NewStrengthSimulator() *StrengthSimulator {
	return &StrengthSimulator{
		HomeAdvantage: defaultHomeAdvantage,
		GoalScale:     defaultGoalScale,
	}
}

var _ Simulator = (*StrengthSimulator)(nil)

// Simulate produces a deterministic score for the fixture using the provided seed.
func (s *StrengthSimulator) Simulate(ctx context.Context, home, away domain.Team, seed int64) domain.Score {
	if err := ctx.Err(); err != nil {
		return domain.Score{}
	}

	rng := rand.New(rand.NewSource(seed))
	homeLambda := s.expectedGoals(home.Strength.AttackPower, away.Strength.DefensePower, true)
	awayLambda := s.expectedGoals(away.Strength.AttackPower, home.Strength.DefensePower, false)

	return domain.Score{
		HomeGoals: samplePoisson(rng, homeLambda),
		AwayGoals: samplePoisson(rng, awayLambda),
	}
}

func (s *StrengthSimulator) expectedGoals(attackPower, defensePower float64, home bool) float64 {
	attack := effectiveRating(attackPower)
	defense := effectiveRating(defensePower)

	rate := s.GoalScale * attack / defense
	if home {
		rate *= s.HomeAdvantage
	}
	return rate
}

func effectiveRating(power float64) float64 {
	if power < domain.MinTeamPower {
		power = domain.MinTeamPower
	}
	if power > domain.MaxTeamPower {
		power = domain.MaxTeamPower
	}
	return power / powerReference
}

// samplePoisson draws from a Poisson distribution using Knuth's algorithm.
func samplePoisson(r *rand.Rand, lambda float64) int {
	if lambda <= 0 {
		return 0
	}
	l := math.Exp(-lambda)
	k := 0
	p := 1.0
	for p > l {
		k++
		p *= r.Float64()
	}
	return k - 1
}
