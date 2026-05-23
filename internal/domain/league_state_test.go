package domain

import "testing"

func TestDeriveLeagueState_Initial(t *testing.T) {
	state := DeriveLeagueState(nil)
	if state.CurrentWeek != InitialWeek || state.CompletedWeeks != 0 || state.IsComplete {
		t.Fatalf("initial: %+v", state)
	}
}

func TestDeriveLeagueState_AfterWeek1(t *testing.T) {
	hg, ag := 1, 0
	matches := []Match{
		{Week: 1, HomeGoals: &hg, AwayGoals: &ag, Status: MatchStatusPlayed},
		{Week: 1, HomeGoals: &hg, AwayGoals: &ag, Status: MatchStatusPlayed},
	}
	state := DeriveLeagueState(matches)
	if state.CurrentWeek != 1 || state.CompletedWeeks != 1 || state.IsComplete {
		t.Fatalf("after week 1: %+v", state)
	}
}

func TestDeriveLeagueState_AfterWeek6(t *testing.T) {
	hg, ag := 1, 0
	var matches []Match
	for week := 1; week <= TotalWeeks; week++ {
		for i := 0; i < MatchesPerWeek; i++ {
			matches = append(matches, Match{
				Week: week, HomeGoals: &hg, AwayGoals: &ag, Status: MatchStatusPlayed,
			})
		}
	}
	state := DeriveLeagueState(matches)
	if state.CurrentWeek != TotalWeeks || !state.IsComplete {
		t.Fatalf("after week 6: %+v", state)
	}
}

func TestWeekFullyPlayed_RequiresTwoMatches(t *testing.T) {
	hg, ag := 1, 0
	matches := []Match{
		{Week: 1, HomeGoals: &hg, AwayGoals: &ag, Status: MatchStatusPlayed},
	}
	if WeekFullyPlayed(matches, 1) {
		t.Fatal("one match should not complete a week")
	}
}

func TestPredictionsAvailable(t *testing.T) {
	if PredictionsAvailable(LeagueState{CurrentWeek: 3}) {
		t.Fatal("week 3 should not unlock predictions")
	}
	if !PredictionsAvailable(LeagueState{CurrentWeek: 4}) {
		t.Fatal("week 4 should unlock predictions")
	}
}
