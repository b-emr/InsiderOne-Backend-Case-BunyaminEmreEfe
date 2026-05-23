package repository

import (
	"context"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

// LeagueRepository manages season metadata and fixture generation.
type LeagueRepository interface {
	GetState(ctx context.Context) (domain.LeagueState, error)
	SaveState(ctx context.Context, state domain.LeagueState) error
	SeedFixtures(ctx context.Context, teams []domain.Team, seed int64) error
	ReplaceFixtures(ctx context.Context, teams []domain.Team, seed int64) error
	ResetLeagueState(ctx context.Context) error
}
