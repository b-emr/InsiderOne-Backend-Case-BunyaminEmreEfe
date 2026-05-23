package repository

import (
	"context"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

// MatchRepository persists and loads fixtures and results.
type MatchRepository interface {
	List(ctx context.Context) ([]domain.Match, error)
	ListByWeek(ctx context.Context, week int) ([]domain.Match, error)
	GetByID(ctx context.Context, id int64) (domain.Match, error)
	UpdateResult(ctx context.Context, id int64, score domain.Score) (domain.Match, error)
	ResetAll(ctx context.Context) error
	Count(ctx context.Context) (int, error)
}
