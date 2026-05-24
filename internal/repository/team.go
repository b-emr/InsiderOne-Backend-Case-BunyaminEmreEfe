package repository

import (
	"context"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

// TeamRepository persists and loads teams.
type TeamRepository interface {
	List(ctx context.Context) ([]domain.Team, error)
	GetByID(ctx context.Context, id int64) (domain.Team, error)
	UpdateStrength(ctx context.Context, id int64, attackPower, defensePower float64) (domain.Team, error)
}
