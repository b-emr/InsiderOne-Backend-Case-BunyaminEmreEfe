package service

import (
	"context"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

// TeamDetails is a team profile with current league statistics and fixtures.
type TeamDetails struct {
	Team     domain.Team
	Standing domain.Standing
	Matches  []domain.Match
}

// TeamService loads and updates team profiles for the API.
type TeamService interface {
	GetDetails(ctx context.Context, teamID int64) (TeamDetails, error)
	UpdateStrength(ctx context.Context, teamID int64, attackPower, defensePower float64) (TeamDetails, error)
}
