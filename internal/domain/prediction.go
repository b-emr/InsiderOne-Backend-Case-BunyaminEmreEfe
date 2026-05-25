package domain

import "errors"

// ErrPredictionsNotAvailable is returned before week 4 has been completed.
var ErrPredictionsNotAvailable = errors.New("predictions available only after week 4")

// ChampionshipPrediction holds estimated title probability for one team.
type ChampionshipPrediction struct {
	TeamID     int64
	TeamName   string
	Percentage float64
}
