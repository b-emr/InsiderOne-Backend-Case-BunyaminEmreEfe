package service

import (
	"context"
	"fmt"
	"sort"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/simulation"
)

const defaultPredictionIterations = 10000

// PredictionServiceImpl estimates title probabilities with Monte Carlo simulation.
type PredictionServiceImpl struct {
	teams      repository.TeamRepository
	matches    repository.MatchRepository
	league     repository.LeagueRepository
	sim        simulation.Simulator
	iterations int
	seed       int64
}

// NewPredictionService constructs a prediction service with injected dependencies.
func NewPredictionService(
	teams repository.TeamRepository,
	matches repository.MatchRepository,
	league repository.LeagueRepository,
	sim simulation.Simulator,
	iterations int,
	seed int64,
) *PredictionServiceImpl {
	if iterations <= 0 {
		iterations = defaultPredictionIterations
	}
	return &PredictionServiceImpl{
		teams:      teams,
		matches:    matches,
		league:     league,
		sim:        sim,
		iterations: iterations,
		seed:       seed,
	}
}

var _ PredictionService = (*PredictionServiceImpl)(nil)

// Championship returns Monte Carlo title probabilities for each team.
func (s *PredictionServiceImpl) Championship(ctx context.Context) ([]domain.ChampionshipPrediction, error) {
	state, err := s.league.GetState(ctx)
	if err != nil {
		return nil, fmt.Errorf("get league state: %w", err)
	}
	if state.CurrentWeek < domain.PredictionsAvailableAfterWeek {
		return nil, domain.ErrPredictionsNotAvailable
	}

	teamList, err := s.teams.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list teams: %w", err)
	}
	matchList, err := s.matches.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list matches: %w", err)
	}

	unplayed := unplayedMatches(matchList)
	if len(unplayed) == 0 {
		return championFromStandings(teamList, matchList), nil
	}

	titles := make(map[int64]int, len(teamList))
	for _, t := range teamList {
		titles[t.ID] = 0
	}

	for i := 0; i < s.iterations; i++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		simulated := simulateFixtureList(ctx, s.sim, teamList, matchList, unplayed, s.simulationSeed(i))
		standings := domain.CalculateStandings(teamList, simulated)
		if len(standings) == 0 {
			continue
		}
		titles[standings[0].TeamID]++
	}

	return toPredictions(teamList, titles, s.iterations), nil
}

func (s *PredictionServiceImpl) simulationSeed(iteration int) int64 {
	return s.seed + int64(iteration)*1_000_000
}

func unplayedMatches(matches []domain.Match) []domain.Match {
	var out []domain.Match
	for _, m := range matches {
		if !m.IsPlayed() {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Week != out[j].Week {
			return out[i].Week < out[j].Week
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func teamsMap(teams []domain.Team) map[int64]domain.Team {
	byID := make(map[int64]domain.Team, len(teams))
	for _, t := range teams {
		byID[t.ID] = t
	}
	return byID
}

func simulateFixtureList(
	ctx context.Context,
	sim simulation.Simulator,
	teams []domain.Team,
	baseMatches []domain.Match,
	unplayed []domain.Match,
	baseSeed int64,
) []domain.Match {
	simulated := make([]domain.Match, len(baseMatches))
	copy(simulated, baseMatches)
	teamsByID := teamsMap(teams)

	byID := make(map[int64]int, len(simulated))
	for i, m := range simulated {
		byID[m.ID] = i
	}

	for _, m := range unplayed {
		home := teamsByID[m.HomeTeamID]
		away := teamsByID[m.AwayTeamID]
		score := sim.Simulate(ctx, home, away, baseSeed+m.ID)
		idx := byID[m.ID]
		hg, ag := score.HomeGoals, score.AwayGoals
		simulated[idx].HomeGoals = &hg
		simulated[idx].AwayGoals = &ag
		simulated[idx].Status = domain.MatchStatusPlayed
	}
	return simulated
}

func championFromStandings(teams []domain.Team, matches []domain.Match) []domain.ChampionshipPrediction {
	standings := domain.CalculateStandings(teams, matches)
	if len(standings) == 0 {
		return nil
	}
	preds := make([]domain.ChampionshipPrediction, len(teams))
	for i, t := range teams {
		pct := 0.0
		if t.ID == standings[0].TeamID {
			pct = 100.0
		}
		preds[i] = domain.ChampionshipPrediction{
			TeamID:     t.ID,
			TeamName:   t.Name,
			Percentage: pct,
		}
	}
	sortPredictions(preds)
	return preds
}

func toPredictions(teams []domain.Team, titles map[int64]int, iterations int) []domain.ChampionshipPrediction {
	preds := make([]domain.ChampionshipPrediction, len(teams))
	var sum float64
	for i, t := range teams {
		pct := float64(titles[t.ID]) / float64(iterations) * 100
		preds[i] = domain.ChampionshipPrediction{
			TeamID:     t.ID,
			TeamName:   t.Name,
			Percentage: pct,
		}
		sum += pct
	}
	if len(preds) > 0 {
		preds[0].Percentage += 100 - sum
	}
	sortPredictions(preds)
	return preds
}

func sortPredictions(preds []domain.ChampionshipPrediction) {
	sort.Slice(preds, func(i, j int) bool {
		if preds[i].Percentage != preds[j].Percentage {
			return preds[i].Percentage > preds[j].Percentage
		}
		return preds[i].TeamName < preds[j].TeamName
	})
}
