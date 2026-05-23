package simulation

import (
	"context"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

// Simulator produces deterministic match outcomes from team strengths.
type Simulator interface {
	Simulate(ctx context.Context, home, away domain.Team, seed int64) domain.Score
}
