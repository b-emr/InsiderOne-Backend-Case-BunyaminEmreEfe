package service

import (
	"context"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

// LeagueService orchestrates season lifecycle and standings.
type LeagueService interface {
	Reset(ctx context.Context) error
	Table(ctx context.Context) ([]domain.Standing, error)
	PlayNextWeek(ctx context.Context) ([]domain.Match, error)
	PlayAll(ctx context.Context) ([]domain.Match, error)
	State(ctx context.Context) (domain.LeagueState, error)
}
