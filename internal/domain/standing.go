package domain

// Standing is a single row in the league table (Premier League scoring rules).
type Standing struct {
	TeamID       int64 `json:"team_id"`
	TeamName     string
	Played       int
	Won          int
	Drawn        int
	Lost         int
	GoalsFor     int
	GoalsAgainst int
	GoalDiff     int
	Points       int
	Rank         int
}
