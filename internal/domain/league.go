package domain

const (
	TeamCount      = 4
	TotalWeeks     = 4
	MatchesPerWeek = 3
	TotalMatches   = TotalWeeks * MatchesPerWeek
)

// LeagueState captures high-level season progress.
type LeagueState struct {
	CurrentWeek    int
	CompletedWeeks int
	IsComplete     bool
}
