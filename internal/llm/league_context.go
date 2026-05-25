package llm

import (
	"encoding/json"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

// LeagueContext is structured league data sent to the LLM (no auth or secrets).
type LeagueContext struct {
	CurrentWeek            int                `json:"current_week"`
	IsFinished             bool               `json:"is_finished"`
	Standings              []StandingEntry    `json:"standings"`
	Teams                  []TeamEntry        `json:"teams"`
	CurrentWeekMatches     []MatchEntry       `json:"current_week_matches"`
	PlayedMatches          []MatchEntry       `json:"played_matches"`
	RemainingFixtures      []MatchEntry       `json:"remaining_fixtures"`
	PredictionsAvailable   bool               `json:"predictions_available"`
	Predictions            []PredictionEntry  `json:"predictions,omitempty"`
}

// TeamEntry is a team profile for LLM context.
type TeamEntry struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	AttackPower  float64 `json:"attack_power"`
	DefensePower float64 `json:"defense_power"`
}

// StandingEntry is one league table row for LLM context.
type StandingEntry struct {
	TeamID       int64  `json:"team_id"`
	TeamName     string `json:"team_name"`
	Rank         int    `json:"rank"`
	Played       int    `json:"played"`
	Won          int    `json:"won"`
	Drawn        int    `json:"drawn"`
	Lost         int    `json:"lost"`
	GoalsFor     int    `json:"goals_for"`
	GoalsAgainst int    `json:"goals_against"`
	GoalDiff     int    `json:"goal_diff"`
	Points       int    `json:"points"`
}

// MatchEntry is a fixture or result for LLM context.
type MatchEntry struct {
	ID           int64  `json:"id"`
	Week         int    `json:"week"`
	HomeTeamID   int64  `json:"home_team_id"`
	AwayTeamID   int64  `json:"away_team_id"`
	HomeTeamName string `json:"home_team_name"`
	AwayTeamName string `json:"away_team_name"`
	HomeGoals    *int   `json:"home_goals,omitempty"`
	AwayGoals    *int   `json:"away_goals,omitempty"`
	Status       string `json:"status"`
}

// PredictionEntry is a championship probability for LLM context.
type PredictionEntry struct {
	TeamID     int64   `json:"team_id"`
	TeamName   string  `json:"team_name"`
	Percentage float64 `json:"percentage"`
}

// JSON returns the context as compact JSON for provider prompts.
func (c LeagueContext) JSON() ([]byte, error) {
	return json.Marshal(c)
}

func teamEntryFromDomain(t domain.Team) TeamEntry {
	return TeamEntry{
		ID:           t.ID,
		Name:         t.Name,
		AttackPower:  t.Strength.AttackPower,
		DefensePower: t.Strength.DefensePower,
	}
}

func standingEntryFromDomain(s domain.Standing) StandingEntry {
	return StandingEntry{
		TeamID:       s.TeamID,
		TeamName:     s.TeamName,
		Rank:         s.Rank,
		Played:       s.Played,
		Won:          s.Won,
		Drawn:        s.Drawn,
		Lost:         s.Lost,
		GoalsFor:     s.GoalsFor,
		GoalsAgainst: s.GoalsAgainst,
		GoalDiff:     s.GoalDiff,
		Points:       s.Points,
	}
}

func matchEntryFromDomain(m domain.Match) MatchEntry {
	return MatchEntry{
		ID:           m.ID,
		Week:         m.Week,
		HomeTeamID:   m.HomeTeamID,
		AwayTeamID:   m.AwayTeamID,
		HomeTeamName: m.HomeTeamName,
		AwayTeamName: m.AwayTeamName,
		HomeGoals:    m.HomeGoals,
		AwayGoals:    m.AwayGoals,
		Status:       string(m.Status),
	}
}

func predictionEntryFromDomain(p domain.ChampionshipPrediction) PredictionEntry {
	return PredictionEntry{
		TeamID:     p.TeamID,
		TeamName:   p.TeamName,
		Percentage: p.Percentage,
	}
}
