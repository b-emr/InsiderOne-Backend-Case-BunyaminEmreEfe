package domain

// MatchStatus describes whether a fixture has been played.
type MatchStatus string

const (
	MatchStatusScheduled MatchStatus = "scheduled"
	MatchStatusPlayed    MatchStatus = "played"
)

// Match is a single fixture between two teams.
type Match struct {
	ID           int64
	Week         int
	HomeTeamID   int64
	AwayTeamID   int64
	HomeGoals    *int
	AwayGoals    *int
	Status       MatchStatus
	HomeTeamName string
	AwayTeamName string
}

// Score holds final goals for a played match.
type Score struct {
	HomeGoals int
	AwayGoals int
}
