package domain

// DeriveLeagueState computes season progress from stored match results.
// CurrentWeek is the latest fully completed week (0 before any week is played).
func DeriveLeagueState(matches []Match) LeagueState {
	completed := 0
	for week := 1; week <= TotalWeeks; week++ {
		if WeekFullyPlayed(matches, week) {
			completed++
			continue
		}
		break
	}

	return LeagueState{
		CompletedWeeks: completed,
		CurrentWeek:    completed,
		IsComplete:     completed >= TotalWeeks,
	}
}

// WeekFullyPlayed reports whether a week has exactly MatchesPerWeek played fixtures.
func WeekFullyPlayed(matches []Match, week int) bool {
	played := 0
	for _, m := range matches {
		if m.Week != week {
			continue
		}
		if !m.IsPlayed() {
			return false
		}
		played++
	}
	return played == MatchesPerWeek
}

// PredictionsAvailable returns true when enough weeks have been completed for title odds.
func PredictionsAvailable(state LeagueState) bool {
	return state.CurrentWeek >= PredictionsAvailableAfterWeek
}
