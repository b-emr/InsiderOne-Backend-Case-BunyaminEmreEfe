package service

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
)

// MatchServiceImpl handles match queries and manual result edits.
type MatchServiceImpl struct {
	matches repository.MatchRepository
	teams   repository.TeamRepository
	league  repository.LeagueRepository
}

// NewMatchService constructs a match service with injected dependencies.
func NewMatchService(
	matches repository.MatchRepository,
	teams repository.TeamRepository,
	league repository.LeagueRepository,
) *MatchServiceImpl {
	return &MatchServiceImpl{
		matches: matches,
		teams:   teams,
		league:  league,
	}
}

var _ MatchService = (*MatchServiceImpl)(nil)

// List returns all matches (integration alias: ListMatches).
func (s *MatchServiceImpl) List(ctx context.Context) ([]domain.Match, error) {
	return s.ListMatches(ctx)
}

// ListMatches returns all matches from persistence.
func (s *MatchServiceImpl) ListMatches(ctx context.Context) ([]domain.Match, error) {
	matches, err := s.matches.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list matches: %w", err)
	}
	return matches, nil
}

// ListByWeek returns matches for one week (integration alias: ListMatchesByWeek).
func (s *MatchServiceImpl) ListByWeek(ctx context.Context, week int) ([]domain.Match, error) {
	return s.ListMatchesByWeek(ctx, week)
}

// ListMatchesByWeek returns matches for one week.
func (s *MatchServiceImpl) ListMatchesByWeek(ctx context.Context, week int) ([]domain.Match, error) {
	matches, err := s.matches.ListByWeek(ctx, week)
	if err != nil {
		return nil, fmt.Errorf("list matches week %d: %w", week, err)
	}
	return matches, nil
}

// Weeks returns distinct week numbers that have fixtures.
func (s *MatchServiceImpl) Weeks(ctx context.Context) ([]int, error) {
	matches, err := s.matches.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list matches for weeks: %w", err)
	}
	seen := make(map[int]struct{})
	for _, m := range matches {
		seen[m.Week] = struct{}{}
	}
	weeks := make([]int, 0, len(seen))
	for w := range seen {
		weeks = append(weeks, w)
	}
	sort.Ints(weeks)
	return weeks, nil
}

// UpdateResult validates and persists an edited match score.
func (s *MatchServiceImpl) UpdateResult(ctx context.Context, matchID int64, score domain.Score) (domain.Match, error) {
	return s.EditMatchResult(ctx, matchID, score.HomeGoals, score.AwayGoals)
}

// EditMatchResult validates and persists an edited match score, then refreshes league state.
func (s *MatchServiceImpl) EditMatchResult(ctx context.Context, matchID int64, homeGoals, awayGoals int) (domain.Match, error) {
	if matchID <= 0 {
		return domain.Match{}, ErrInvalidMatchID
	}
	if homeGoals < 0 || awayGoals < 0 {
		return domain.Match{}, ErrInvalidGoals
	}

	if _, err := s.matches.GetByID(ctx, matchID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return domain.Match{}, repository.ErrNotFound
		}
		return domain.Match{}, fmt.Errorf("get match %d: %w", matchID, err)
	}

	updated, err := s.matches.UpdateResult(ctx, matchID, domain.Score{
		HomeGoals: homeGoals,
		AwayGoals: awayGoals,
	})
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return domain.Match{}, repository.ErrNotFound
		}
		return domain.Match{}, fmt.Errorf("update match %d: %w", matchID, err)
	}

	if err := s.refreshDerivedState(ctx); err != nil {
		return domain.Match{}, err
	}
	return updated, nil
}

// refreshDerivedState recalculates standings from played matches and updates league state.
// No prediction cache exists yet; standings are always derived on demand.
func (s *MatchServiceImpl) refreshDerivedState(ctx context.Context) error {
	matchList, err := s.matches.List(ctx)
	if err != nil {
		return fmt.Errorf("list matches for refresh: %w", err)
	}
	teamList, err := s.teams.List(ctx)
	if err != nil {
		return fmt.Errorf("list teams for refresh: %w", err)
	}

	_ = domain.CalculateStandings(teamList, matchList)

	state := domain.DeriveLeagueState(matchList)
	if err := s.league.SaveState(ctx, state); err != nil {
		return fmt.Errorf("save league state: %w", err)
	}
	return nil
}
