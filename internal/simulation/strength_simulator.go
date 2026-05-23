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
)

// StrengthSimulator generates goals from team attack/defense ratings.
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
	homeLambda := s.expectedGoals(home.Strength.Attack, away.Strength.Defense, true)
	awayLambda := s.expectedGoals(away.Strength.Attack, home.Strength.Defense, false)

	return domain.Score{
		HomeGoals: samplePoisson(rng, homeLambda),
		AwayGoals: samplePoisson(rng, awayLambda),
	}
}

func (s *StrengthSimulator) expectedGoals(attack, defense float64, home bool) float64 {
	attack = max(attack, 0.1)
	defense = max(defense, 0.1)

	rate := s.GoalScale * attack / defense
	if home {
		rate *= s.HomeAdvantage
	}
	return rate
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

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
