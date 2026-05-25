package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
)

// TeamServiceImpl loads team details using existing league and match services.
type TeamServiceImpl struct {
	teams   repository.TeamRepository
	league  LeagueService
	matches MatchService
}

// NewTeamService constructs a team service with injected dependencies.
func NewTeamService(
	teams repository.TeamRepository,
	league LeagueService,
	matches MatchService,
) *TeamServiceImpl {
	return &TeamServiceImpl{
		teams:   teams,
		league:  league,
		matches: matches,
	}
}

var _ TeamService = (*TeamServiceImpl)(nil)

// GetDetails returns team fields, current standing, and all fixtures involving the team.
func (s *TeamServiceImpl) GetDetails(ctx context.Context, teamID int64) (TeamDetails, error) {
	if teamID <= 0 {
		return TeamDetails{}, ErrInvalidTeamID
	}

	team, err := s.teams.GetByID(ctx, teamID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return TeamDetails{}, repository.ErrNotFound
		}
		return TeamDetails{}, fmt.Errorf("get team %d: %w", teamID, err)
	}

	table, err := s.league.Table(ctx)
	if err != nil {
		return TeamDetails{}, fmt.Errorf("league table: %w", err)
	}

	standing, ok := standingForTeam(table, teamID)
	if !ok {
		return TeamDetails{}, fmt.Errorf("standing for team %d not found", teamID)
	}

	matchList, err := s.matches.List(ctx)
	if err != nil {
		return TeamDetails{}, fmt.Errorf("list matches: %w", err)
	}

	return TeamDetails{
		Team:     team,
		Standing: standing,
		Matches:  matchesForTeam(matchList, teamID),
	}, nil
}

// UpdateStrength updates editable team ratings and returns the refreshed team detail.
func (s *TeamServiceImpl) UpdateStrength(
	ctx context.Context,
	teamID int64,
	attackPower, defensePower float64,
) (TeamDetails, error) {
	actor, err := ActorFromContext(ctx)
	if err != nil {
		return TeamDetails{}, err
	}
	if err := AuthorizeTeamUpdate(actor, teamID); err != nil {
		return TeamDetails{}, err
	}

	if teamID <= 0 {
		return TeamDetails{}, ErrInvalidTeamID
	}
	if !domain.ValidTeamPower(attackPower) {
		return TeamDetails{}, ErrInvalidAttackPower
	}
	if !domain.ValidTeamPower(defensePower) {
		return TeamDetails{}, ErrInvalidDefensePower
	}

	if _, err := s.teams.UpdateStrength(ctx, teamID, attackPower, defensePower); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return TeamDetails{}, repository.ErrNotFound
		}
		return TeamDetails{}, fmt.Errorf("update team %d strength: %w", teamID, err)
	}

	return s.GetDetails(ctx, teamID)
}

func standingForTeam(table []domain.Standing, teamID int64) (domain.Standing, bool) {
	for _, row := range table {
		if row.TeamID == teamID {
			return row, true
		}
	}
	return domain.Standing{}, false
}

func matchesForTeam(matches []domain.Match, teamID int64) []domain.Match {
	out := make([]domain.Match, 0, len(matches))
	for _, m := range matches {
		if m.HomeTeamID == teamID || m.AwayTeamID == teamID {
			out = append(out, m)
		}
	}
	return out
}
