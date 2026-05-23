package service

import (
	"context"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

// MatchService handles fixture queries and manual result edits.
type MatchService interface {
	List(ctx context.Context) ([]domain.Match, error)
	ListByWeek(ctx context.Context, week int) ([]domain.Match, error)
	UpdateResult(ctx context.Context, matchID int64, score domain.Score) (domain.Match, error)
	Weeks(ctx context.Context) ([]int, error)
}
