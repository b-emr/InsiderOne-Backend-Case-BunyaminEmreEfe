package domain

const (
	TeamCount      = 4
	TotalWeeks     = 6
	MatchesPerWeek = 2
	TotalMatches   = TotalWeeks * MatchesPerWeek
	InitialWeek    = 0
	// PredictionsAvailableAfterWeek is the latest played week required before title odds appear.
	PredictionsAvailableAfterWeek = 4
)

// LeagueState captures high-level season progress.
type LeagueState struct {
	CurrentWeek    int
	CompletedWeeks int
	IsComplete     bool
}
