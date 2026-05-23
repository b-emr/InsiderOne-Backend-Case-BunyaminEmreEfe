package handler

import "github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"

// Handlers groups HTTP handlers with injected service dependencies.
type Handlers struct {
	League     LeagueHandler
	Match      MatchHandler
	Prediction PredictionHandler
	Team       TeamHandler
}

// NewHandlers builds handlers from service interfaces.
func NewHandlers(
	leagueSvc service.LeagueService,
	matchSvc service.MatchService,
	predictionSvc service.PredictionService,
	leagueUISvc service.LeagueUIService,
	teamSvc service.TeamService,
) Handlers {
	return Handlers{
		League: LeagueHandler{league: leagueSvc, ui: leagueUISvc},
		Match:  MatchHandler{match: matchSvc},
		Prediction: PredictionHandler{
			league:     leagueSvc,
			prediction: predictionSvc,
		},
		Team: TeamHandler{team: teamSvc},
	}
}
