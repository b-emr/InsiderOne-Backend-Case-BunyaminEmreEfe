package service

import (
	"context"
	"fmt"
	"sort"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/simulation"
)

// LeagueServiceImpl orchestrates league lifecycle using repositories and a simulator.
type LeagueServiceImpl struct {
	teams   repository.TeamRepository
	matches repository.MatchRepository
	league  repository.LeagueRepository
	sim     simulation.Simulator
	seed    int64
}

// NewLeagueService constructs a league service with injected dependencies.
func NewLeagueService(
	teams repository.TeamRepository,
	matches repository.MatchRepository,
	league repository.LeagueRepository,
	sim simulation.Simulator,
	seed int64,
) *LeagueServiceImpl {
	return &LeagueServiceImpl{
		teams:   teams,
		matches: matches,
		league:  league,
		sim:     sim,
		seed:    seed,
	}
}

var _ LeagueService = (*LeagueServiceImpl)(nil)

// Reset clears all results, restores initial league progress, and keeps teams intact.
// When a full 6-week schedule already exists, fixtures are preserved; otherwise a new
// schedule is generated from the simulation seed.
func (s *LeagueServiceImpl) Reset(ctx context.Context) error {
	teamList, err := s.teams.List(ctx)
	if err != nil {
		return fmt.Errorf("list teams: %w", err)
	}
	if len(teamList) != domain.TeamCount {
		return fmt.Errorf("reset: expected %d teams, got %d", domain.TeamCount, len(teamList))
	}

	matchCount, err := s.matches.Count(ctx)
	if err != nil {
		return fmt.Errorf("count matches: %w", err)
	}

	if matchCount == domain.TotalMatches {
		if err := s.matches.ResetAll(ctx); err != nil {
			return fmt.Errorf("reset match results: %w", err)
		}
	} else {
		if err := s.league.ReplaceFixtures(ctx, teamList, s.seed); err != nil {
			return fmt.Errorf("replace fixtures: %w", err)
		}
	}

	if err := s.league.ResetLeagueState(ctx); err != nil {
		return fmt.Errorf("reset league state: %w", err)
	}
	return nil
}

// Table returns standings recalculated from all played matches.
func (s *LeagueServiceImpl) Table(ctx context.Context) ([]domain.Standing, error) {
	teamList, err := s.teams.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list teams: %w", err)
	}
	matchList, err := s.matches.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list matches: %w", err)
	}
	return domain.CalculateStandings(teamList, matchList), nil
}

// State returns current league progress from persistence.
func (s *LeagueServiceImpl) State(ctx context.Context) (domain.LeagueState, error) {
	state, err := s.league.GetState(ctx)
	if err != nil {
		return domain.LeagueState{}, fmt.Errorf("get league state: %w", err)
	}
	return state, nil
}

// PlayNextWeek simulates every unplayed match in the earliest week with fixtures left.
func (s *LeagueServiceImpl) PlayNextWeek(ctx context.Context) ([]domain.Match, error) {
	all, err := s.matches.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list matches: %w", err)
	}
	week, ok := nextUnplayedWeek(all)
	if !ok {
		return nil, ErrNoUnplayedWeeks
	}
	played, err := s.playWeek(ctx, week)
	if err != nil {
		return nil, err
	}
	if err := s.syncLeagueState(ctx); err != nil {
		return nil, err
	}
	return played, nil
}

// PlayAll simulates every remaining unplayed week in order.
func (s *LeagueServiceImpl) PlayAll(ctx context.Context) ([]domain.Match, error) {
	var played []domain.Match
	for {
		weekMatches, err := s.PlayNextWeek(ctx)
		if err != nil {
			if err == ErrNoUnplayedWeeks {
				break
			}
			return nil, err
		}
		played = append(played, weekMatches...)
	}
	return played, nil
}

func (s *LeagueServiceImpl) playWeek(ctx context.Context, week int) ([]domain.Match, error) {
	weekMatches, err := s.matches.ListByWeek(ctx, week)
	if err != nil {
		return nil, fmt.Errorf("list matches week %d: %w", week, err)
	}

	var unplayed []domain.Match
	for _, m := range weekMatches {
		if !m.IsPlayed() {
			unplayed = append(unplayed, m)
		}
	}
	if len(unplayed) == 0 {
		return nil, fmt.Errorf("week %d has no unplayed matches", week)
	}

	sort.Slice(unplayed, func(i, j int) bool {
		return unplayed[i].ID < unplayed[j].ID
	})

	teamsByID, err := s.teamsByID(ctx)
	if err != nil {
		return nil, err
	}

	var played []domain.Match
	for _, m := range unplayed {
		home, ok := teamsByID[m.HomeTeamID]
		if !ok {
			return nil, fmt.Errorf("home team %d not found", m.HomeTeamID)
		}
		away, ok := teamsByID[m.AwayTeamID]
		if !ok {
			return nil, fmt.Errorf("away team %d not found", m.AwayTeamID)
		}

		score := s.sim.Simulate(ctx, home, away, matchSeed(s.seed, m.ID))
		updated, err := s.matches.UpdateResult(ctx, m.ID, score)
		if err != nil {
			return nil, fmt.Errorf("update match %d: %w", m.ID, err)
		}
		played = append(played, updated)
	}
	return played, nil
}

func (s *LeagueServiceImpl) syncLeagueState(ctx context.Context) error {
	matchList, err := s.matches.List(ctx)
	if err != nil {
		return fmt.Errorf("list matches for state: %w", err)
	}
	state := deriveLeagueState(matchList)
	if err := s.league.SaveState(ctx, state); err != nil {
		return fmt.Errorf("save league state: %w", err)
	}
	return nil
}

func (s *LeagueServiceImpl) teamsByID(ctx context.Context) (map[int64]domain.Team, error) {
	teamList, err := s.teams.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list teams: %w", err)
	}
	byID := make(map[int64]domain.Team, len(teamList))
	for _, t := range teamList {
		byID[t.ID] = t
	}
	return byID, nil
}

func nextUnplayedWeek(matches []domain.Match) (int, bool) {
	for week := 1; week <= domain.TotalWeeks; week++ {
		for _, m := range matches {
			if m.Week == week && !m.IsPlayed() {
				return week, true
			}
		}
	}
	return 0, false
}

func deriveLeagueState(matches []domain.Match) domain.LeagueState {
	completed := 0
	for week := 1; week <= domain.TotalWeeks; week++ {
		if weekFullyPlayed(matches, week) {
			completed++
			continue
		}
		break
	}

	state := domain.LeagueState{
		CompletedWeeks: completed,
		CurrentWeek:    completed + 1,
		IsComplete:     completed >= domain.TotalWeeks,
	}
	if state.IsComplete {
		state.CurrentWeek = domain.TotalWeeks + 1
	}
	return state
}

func weekFullyPlayed(matches []domain.Match, week int) bool {
	hasMatch := false
	for _, m := range matches {
		if m.Week != week {
			continue
		}
		hasMatch = true
		if !m.IsPlayed() {
			return false
		}
	}
	return hasMatch
}

func matchSeed(base, matchID int64) int64 {
	return base + matchID
}
