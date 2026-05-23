package domain

// ChampionshipPrediction holds estimated title probability for one team.
type ChampionshipPrediction struct {
	TeamID     int64
	TeamName   string
	Percentage float64
}
