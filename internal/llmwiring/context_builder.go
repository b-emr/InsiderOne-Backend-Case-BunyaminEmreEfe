package llmwiring

import (
	"context"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/llm"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
)

// NewLeagueContextBuilderFromServices wires the builder from application services.
func NewLeagueContextBuilderFromServices(
	league service.LeagueService,
	matches service.MatchService,
	prediction service.PredictionService,
	teams repository.TeamRepository,
) *llm.LeagueContextBuilder {
	return llm.NewLeagueContextBuilder(serviceLeagueContextSource{
		league:     league,
		matches:    matches,
		prediction: prediction,
		teams:      teams,
	})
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
