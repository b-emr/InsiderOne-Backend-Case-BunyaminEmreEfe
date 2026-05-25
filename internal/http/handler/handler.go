package handler

import "github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"

// Handlers groups HTTP handlers with injected service dependencies.
type Handlers struct {
	Auth       AuthHandler
	League     LeagueHandler
	Match      MatchHandler
	Prediction PredictionHandler
	Team       TeamHandler
	LLM        LLMHandler
}

// NewHandlers builds handlers from service interfaces.
func NewHandlers(
	authSvc service.AuthService,
	leagueSvc service.LeagueService,
	matchSvc service.MatchService,
	predictionSvc service.PredictionService,
	leagueUISvc service.LeagueUIService,
	teamSvc service.TeamService,
	llmSvc service.LLMService,
) Handlers {
	return Handlers{
		Auth: AuthHandler{auth: authSvc},
		League: LeagueHandler{league: leagueSvc, ui: leagueUISvc},
		Match:  MatchHandler{match: matchSvc},
		Prediction: PredictionHandler{
			league:     leagueSvc,
			prediction: predictionSvc,
		},
		Team: TeamHandler{team: teamSvc},
		LLM:  LLMHandler{llm: llmSvc},
	}
}
