package response

import (
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
)

const predictionsUnavailableMessage = "Predictions will be available after week 4"

// LeagueStateResponse is the aggregate payload for the static frontend.
type LeagueStateResponse struct {
	CurrentWeek        int                `json:"current_week"`
	IsFinished         bool               `json:"is_finished"`
	Standings          []domain.Standing  `json:"standings"`
	CurrentWeekMatches []domain.Match     `json:"current_week_matches"`
	Predictions        PredictionsSection `json:"predictions"`
	Champion           *ChampionInfo      `json:"champion"`
}

// PredictionsSection holds championship prediction data or an availability message.
type PredictionsSection struct {
	Available bool                            `json:"available"`
	Message   string                          `json:"message,omitempty"`
	Items     []domain.ChampionshipPrediction `json:"items"`
}

// ChampionInfo identifies the title winner when the season is finished.
type ChampionInfo struct {
	TeamID   int64  `json:"team_id"`
	TeamName string `json:"team_name"`
}

// LeagueStateFromAggregate maps a composed service model to the HTTP response.
func LeagueStateFromAggregate(agg service.LeagueAggregateState) LeagueStateResponse {
	predictions := PredictionsSection{
		Available: agg.PredictionsAvailable,
		Items:     agg.Predictions,
	}
	if predictions.Items == nil {
		predictions.Items = []domain.ChampionshipPrediction{}
	}
	if !agg.PredictionsAvailable {
		predictions.Message = predictionsUnavailableMessage
	}

	var champion *ChampionInfo
	if agg.Champion != nil {
		champion = &ChampionInfo{
			TeamID:   agg.Champion.TeamID,
			TeamName: agg.Champion.TeamName,
		}
	}

	return LeagueStateResponse{
		CurrentWeek:        agg.CurrentWeek,
		IsFinished:         agg.IsFinished,
		Standings:          agg.Standings,
		CurrentWeekMatches: agg.CurrentWeekMatches,
		Predictions:        predictions,
		Champion:           champion,
	}
}
