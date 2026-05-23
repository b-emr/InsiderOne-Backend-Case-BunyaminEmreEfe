package domain

import "sort"

const (
	pointsWin  = 3
	pointsDraw = 1
	pointsLoss = 0
)

type standingAccumulator struct {
	teamID   int64
	teamName string
	played   int
	won      int
	drawn    int
	lost     int
	goalsFor int
	goalsAgainst int
	points   int
}

// IsPlayed reports whether the match has a recorded result.
func (m Match) IsPlayed() bool {
	return m.Status == MatchStatusPlayed && m.HomeGoals != nil && m.AwayGoals != nil
}

// CalculateStandings builds a ranked league table from teams and played matches.
// Unplayed matches are ignored. Teams with no played matches appear with zero stats.
func CalculateStandings(teams []Team, matches []Match) []Standing {
	byID := make(map[int64]*standingAccumulator, len(teams))
	for _, t := range teams {
		byID[t.ID] = &standingAccumulator{
			teamID:   t.ID,
			teamName: t.Name,
		}
	}

	for _, m := range matches {
		if !m.IsPlayed() {
			continue
		}
		home := byID[m.HomeTeamID]
		away := byID[m.AwayTeamID]
		if home == nil || away == nil {
			continue
		}

		hg, ag := *m.HomeGoals, *m.AwayGoals
		applyResult(home, hg, ag)
		applyResult(away, ag, hg)
	}

	rows := make([]Standing, 0, len(byID))
	for _, acc := range byID {
		rows = append(rows, acc.toStanding())
	}

	sortStandings(rows)
	for i := range rows {
		rows[i].Rank = i + 1
	}
	return rows
}

func applyResult(acc *standingAccumulator, goalsFor, goalsAgainst int) {
	acc.played++
	acc.goalsFor += goalsFor
	acc.goalsAgainst += goalsAgainst

	switch {
	case goalsFor > goalsAgainst:
		acc.won++
		acc.points += pointsWin
	case goalsFor < goalsAgainst:
		acc.lost++
		acc.points += pointsLoss
	default:
		acc.drawn++
		acc.points += pointsDraw
	}
}

func (a *standingAccumulator) toStanding() Standing {
	return Standing{
		TeamID:       a.teamID,
		TeamName:     a.teamName,
		Played:       a.played,
		Won:          a.won,
		Drawn:        a.drawn,
		Lost:         a.lost,
		GoalsFor:     a.goalsFor,
		GoalsAgainst: a.goalsAgainst,
		GoalDiff:     a.goalsFor - a.goalsAgainst,
		Points:       a.points,
	}
}

func sortStandings(rows []Standing) {
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.Points != b.Points {
			return a.Points > b.Points
		}
		if a.GoalDiff != b.GoalDiff {
			return a.GoalDiff > b.GoalDiff
		}
		if a.GoalsFor != b.GoalsFor {
			return a.GoalsFor > b.GoalsFor
		}
		return a.TeamName < b.TeamName
	})
}
