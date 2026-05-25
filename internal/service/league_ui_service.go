package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

// LeagueUIService composes league, match, and prediction services for the UI aggregate endpoint.
type LeagueUIService interface {
	AggregateState(ctx context.Context) (LeagueAggregateState, error)
}

// LeagueAggregateState is the composed application state for the frontend.
type LeagueAggregateState struct {
	CurrentWeek          int
	IsFinished           bool
	Standings            []domain.Standing
	CurrentWeekMatches   []domain.Match
	PredictionsAvailable bool
	Predictions          []domain.ChampionshipPrediction
	Champion             *LeagueChampion
}

// LeagueChampion identifies the title winner when the league is finished.
type LeagueChampion struct {
	TeamID   int64
	TeamName string
}

// LeagueUIComposer aggregates data from existing services without duplicating rules.
type LeagueUIComposer struct {
	league     LeagueService
	matches    MatchService
	prediction PredictionService
}

// NewLeagueUIComposer constructs a UI aggregate composer.
func NewLeagueUIComposer(
	league LeagueService,
	matches MatchService,
	prediction PredictionService,
) *LeagueUIComposer {
	return &LeagueUIComposer{
		league:     league,
		matches:    matches,
		prediction: prediction,
	}
}

var _ LeagueUIService = (*LeagueUIComposer)(nil)

// AggregateState builds the full league screen state for the frontend.
func (c *LeagueUIComposer) AggregateState(ctx context.Context) (LeagueAggregateState, error) {
	progress, err := c.league.State(ctx)
	if err != nil {
		return LeagueAggregateState{}, fmt.Errorf("league state: %w", err)
	}

	standings, err := c.league.Table(ctx)
	if err != nil {
		return LeagueAggregateState{}, fmt.Errorf("standings: %w", err)
	}

	displayWeek := progress.CurrentWeek
	if progress.IsComplete {
		displayWeek = domain.TotalWeeks
	}

	var weekMatches []domain.Match
	if displayWeek > domain.InitialWeek {
		weekMatches, err = c.matches.ListByWeek(ctx, displayWeek)
		if err != nil {
			return LeagueAggregateState{}, fmt.Errorf("week %d matches: %w", displayWeek, err)
		}
	}

	agg := LeagueAggregateState{
		CurrentWeek:        progress.CurrentWeek,
		IsFinished:         progress.IsComplete,
		Standings:          standings,
		CurrentWeekMatches: weekMatches,
		Predictions:        []domain.ChampionshipPrediction{},
	}

	if !domain.PredictionsAvailable(progress) {
		return agg, nil
	}

	predictions, err := c.prediction.Championship(ctx)
	if err != nil {
		if errors.Is(err, domain.ErrPredictionsNotAvailable) {
			return agg, nil
		}
		return LeagueAggregateState{}, fmt.Errorf("predictions: %w", err)
	}

	agg.PredictionsAvailable = true
	agg.Predictions = predictions

	if progress.IsComplete && len(standings) > 0 {
		agg.Champion = &LeagueChampion{
			TeamID:   standings[0].TeamID,
			TeamName: standings[0].TeamName,
		}
	}

	return agg, nil
}
