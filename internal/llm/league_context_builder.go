package llm

import (
	"context"
	"errors"
	"fmt"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
)

// LeagueContextSource loads league data through existing services and repositories.
type LeagueContextSource interface {
	LeagueState(ctx context.Context) (domain.LeagueState, error)
	Standings(ctx context.Context) ([]domain.Standing, error)
	Teams(ctx context.Context) ([]domain.Team, error)
	Matches(ctx context.Context) ([]domain.Match, error)
	MatchesByWeek(ctx context.Context, week int) ([]domain.Match, error)
	ChampionshipPredictions(ctx context.Context) ([]domain.ChampionshipPrediction, error)
}

// LeagueContextBuilder assembles LeagueContext for LLM requests.
type LeagueContextBuilder struct {
	source LeagueContextSource
}

// NewLeagueContextBuilder constructs a builder with injected data sources.
func NewLeagueContextBuilder(source LeagueContextSource) *LeagueContextBuilder {
	return &LeagueContextBuilder{source: source}
}

// NewLeagueContextBuilderFromServices wires the builder from application services.
func NewLeagueContextBuilderFromServices(
	league service.LeagueService,
	matches service.MatchService,
	prediction service.PredictionService,
	teams repository.TeamRepository,
) *LeagueContextBuilder {
	return NewLeagueContextBuilder(serviceLeagueContextSource{
		league:     league,
		matches:    matches,
		prediction: prediction,
		teams:      teams,
	})
}

// Build loads league data and returns JSON-serializable context (no auth fields).
func (b *LeagueContextBuilder) Build(ctx context.Context) (LeagueContext, error) {
	if b.source == nil {
		return LeagueContext{}, fmt.Errorf("league context source not configured")
	}

	progress, err := b.source.LeagueState(ctx)
	if err != nil {
		return LeagueContext{}, fmt.Errorf("league state: %w", err)
	}

	standings, err := b.source.Standings(ctx)
	if err != nil {
		return LeagueContext{}, fmt.Errorf("standings: %w", err)
	}

	teamList, err := b.source.Teams(ctx)
	if err != nil {
		return LeagueContext{}, fmt.Errorf("teams: %w", err)
	}

	allMatches, err := b.source.Matches(ctx)
	if err != nil {
		return LeagueContext{}, fmt.Errorf("matches: %w", err)
	}

	displayWeek := progress.CurrentWeek
	if progress.IsComplete {
		displayWeek = domain.TotalWeeks
	}

	var currentWeekMatches []domain.Match
	if displayWeek > domain.InitialWeek {
		currentWeekMatches, err = b.source.MatchesByWeek(ctx, displayWeek)
		if err != nil {
			return LeagueContext{}, fmt.Errorf("week %d matches: %w", displayWeek, err)
		}
	}

	played, remaining := splitMatches(allMatches)

	ctxOut := LeagueContext{
		CurrentWeek:          progress.CurrentWeek,
		IsFinished:           progress.IsComplete,
		Standings:            standingEntries(standings),
		Teams:                teamEntries(teamList),
		CurrentWeekMatches:   matchEntries(currentWeekMatches),
		PlayedMatches:        matchEntries(played),
		RemainingFixtures:    matchEntries(remaining),
		PredictionsAvailable: domain.PredictionsAvailable(progress),
		Predictions:          []PredictionEntry{},
	}

	if !ctxOut.PredictionsAvailable {
		return ctxOut, nil
	}

	predictions, err := b.source.ChampionshipPredictions(ctx)
	if err != nil {
		if errors.Is(err, service.ErrPredictionsNotAvailable) {
			return ctxOut, nil
		}
		return LeagueContext{}, fmt.Errorf("predictions: %w", err)
	}

	ctxOut.Predictions = predictionEntries(predictions)
	return ctxOut, nil
}

func splitMatches(matches []domain.Match) (played, remaining []domain.Match) {
	for _, m := range matches {
		if m.IsPlayed() {
			played = append(played, m)
			continue
		}
		if m.Status == domain.MatchStatusScheduled {
			remaining = append(remaining, m)
		}
	}
	return played, remaining
}

func teamEntries(teams []domain.Team) []TeamEntry {
	out := make([]TeamEntry, len(teams))
	for i, t := range teams {
		out[i] = teamEntryFromDomain(t)
	}
	return out
}

func standingEntries(rows []domain.Standing) []StandingEntry {
	out := make([]StandingEntry, len(rows))
	for i, s := range rows {
		out[i] = standingEntryFromDomain(s)
	}
	return out
}

func matchEntries(matches []domain.Match) []MatchEntry {
	out := make([]MatchEntry, len(matches))
	for i, m := range matches {
		out[i] = matchEntryFromDomain(m)
	}
	return out
}

func predictionEntries(preds []domain.ChampionshipPrediction) []PredictionEntry {
	out := make([]PredictionEntry, len(preds))
	for i, p := range preds {
		out[i] = predictionEntryFromDomain(p)
	}
	return out
}

type serviceLeagueContextSource struct {
	league     service.LeagueService
	matches    service.MatchService
	prediction service.PredictionService
	teams      repository.TeamRepository
}

func (s serviceLeagueContextSource) LeagueState(ctx context.Context) (domain.LeagueState, error) {
	return s.league.State(ctx)
}

func (s serviceLeagueContextSource) Standings(ctx context.Context) ([]domain.Standing, error) {
	return s.league.Table(ctx)
}

func (s serviceLeagueContextSource) Teams(ctx context.Context) ([]domain.Team, error) {
	return s.teams.List(ctx)
}

func (s serviceLeagueContextSource) Matches(ctx context.Context) ([]domain.Match, error) {
	return s.matches.List(ctx)
}

func (s serviceLeagueContextSource) MatchesByWeek(ctx context.Context, week int) ([]domain.Match, error) {
	return s.matches.ListByWeek(ctx, week)
}

func (s serviceLeagueContextSource) ChampionshipPredictions(ctx context.Context) ([]domain.ChampionshipPrediction, error) {
	return s.prediction.Championship(ctx)
}
