package domain

import (
	"testing"
)

func intPtr(v int) *int { return &v }

func TestCalculateStandings(t *testing.T) {
	teams := []Team{
		{ID: 1, Name: "Arsenal"},
		{ID: 2, Name: "Chelsea"},
		{ID: 3, Name: "Liverpool"},
		{ID: 4, Name: "Manchester City"},
	}

	tests := []struct {
		name    string
		matches []Match
		want    map[int64]Standing
	}{
		{
			name: "win and loss",
			matches: []Match{
				playedMatch(1, 1, 2, 2, 0),
			},
			want: map[int64]Standing{
				1: {TeamID: 1, TeamName: "Arsenal", Played: 1, Won: 1, GoalsFor: 2, GoalsAgainst: 0, GoalDiff: 2, Points: 3, Rank: 1},
				2: {TeamID: 2, TeamName: "Chelsea", Played: 1, Lost: 1, GoalsFor: 0, GoalsAgainst: 2, GoalDiff: -2, Points: 0, Rank: 4},
				3: {TeamID: 3, TeamName: "Liverpool", Played: 0, Points: 0, Rank: 2},
				4: {TeamID: 4, TeamName: "Manchester City", Played: 0, Points: 0, Rank: 3},
			},
		},
		{
			name: "draw",
			matches: []Match{
				playedMatch(1, 1, 2, 1, 1),
			},
			want: map[int64]Standing{
				1: {TeamID: 1, TeamName: "Arsenal", Played: 1, Drawn: 1, GoalsFor: 1, GoalsAgainst: 1, GoalDiff: 0, Points: 1, Rank: 1},
				2: {TeamID: 2, TeamName: "Chelsea", Played: 1, Drawn: 1, GoalsFor: 1, GoalsAgainst: 1, GoalDiff: 0, Points: 1, Rank: 2},
				3: {TeamID: 3, TeamName: "Liverpool", Played: 0, Points: 0, Rank: 3},
				4: {TeamID: 4, TeamName: "Manchester City", Played: 0, Points: 0, Rank: 4},
			},
		},
		{
			name: "multiple matches",
			matches: []Match{
				playedMatch(1, 1, 2, 3, 1),
				playedMatch(2, 1, 3, 0, 2),
			},
			want: map[int64]Standing{
				3: {TeamID: 3, TeamName: "Liverpool", Played: 1, Won: 1, GoalsFor: 2, GoalsAgainst: 0, GoalDiff: 2, Points: 3, Rank: 1},
				1: {TeamID: 1, TeamName: "Arsenal", Played: 2, Won: 1, Lost: 1, GoalsFor: 3, GoalsAgainst: 3, GoalDiff: 0, Points: 3, Rank: 2},
				4: {TeamID: 4, TeamName: "Manchester City", Played: 0, Points: 0, Rank: 3},
				2: {TeamID: 2, TeamName: "Chelsea", Played: 1, Lost: 1, GoalsFor: 1, GoalsAgainst: 3, GoalDiff: -2, Points: 0, Rank: 4},
			},
		},
		{
			name: "ranking tie-breakers",
			matches: []Match{
				playedMatch(1, 1, 2, 2, 0),
				playedMatch(2, 3, 4, 3, 0),
				playedMatch(3, 1, 3, 1, 0),
				playedMatch(4, 2, 4, 2, 0),
			},
			want: map[int64]Standing{
				1: {TeamID: 1, TeamName: "Arsenal", Played: 2, Won: 2, GoalsFor: 3, GoalsAgainst: 0, GoalDiff: 3, Points: 6, Rank: 1},
				3: {TeamID: 3, TeamName: "Liverpool", Played: 2, Won: 1, Lost: 1, GoalsFor: 3, GoalsAgainst: 1, GoalDiff: 2, Points: 3, Rank: 2},
				2: {TeamID: 2, TeamName: "Chelsea", Played: 2, Won: 1, Lost: 1, GoalsFor: 2, GoalsAgainst: 2, GoalDiff: 0, Points: 3, Rank: 3},
				4: {TeamID: 4, TeamName: "Manchester City", Played: 2, Lost: 2, GoalsFor: 0, GoalsAgainst: 5, GoalDiff: -5, Points: 0, Rank: 4},
			},
		},
		{
			name: "tie-breaker by goals for",
			matches: []Match{
				playedMatch(1, 1, 4, 3, 1),
				playedMatch(2, 2, 3, 2, 0),
			},
			want: map[int64]Standing{
				1: {TeamID: 1, TeamName: "Arsenal", Played: 1, Won: 1, GoalsFor: 3, GoalsAgainst: 1, GoalDiff: 2, Points: 3, Rank: 1},
				2: {TeamID: 2, TeamName: "Chelsea", Played: 1, Won: 1, GoalsFor: 2, GoalsAgainst: 0, GoalDiff: 2, Points: 3, Rank: 2},
			},
		},
		{
			name: "tie-breaker by team name",
			matches: []Match{
				playedMatch(1, 1, 2, 1, 1),
			},
			want: map[int64]Standing{
				1: {TeamID: 1, TeamName: "Arsenal", Played: 1, Drawn: 1, GoalsFor: 1, GoalsAgainst: 1, GoalDiff: 0, Points: 1, Rank: 1},
				2: {TeamID: 2, TeamName: "Chelsea", Played: 1, Drawn: 1, GoalsFor: 1, GoalsAgainst: 1, GoalDiff: 0, Points: 1, Rank: 2},
			},
		},
		{
			name: "unplayed matches ignored",
			matches: []Match{
				playedMatch(1, 1, 2, 1, 0),
				{
					ID: 99, Week: 2, HomeTeamID: 3, AwayTeamID: 4,
					Status: MatchStatusScheduled,
				},
				{
					ID: 100, Week: 2, HomeTeamID: 3, AwayTeamID: 4,
					HomeGoals: intPtr(5), AwayGoals: intPtr(0),
					Status: MatchStatusScheduled,
				},
			},
			want: map[int64]Standing{
				1: {TeamID: 1, TeamName: "Arsenal", Played: 1, Won: 1, GoalsFor: 1, GoalsAgainst: 0, GoalDiff: 1, Points: 3, Rank: 1},
				2: {TeamID: 2, TeamName: "Chelsea", Played: 1, Lost: 1, GoalsFor: 0, GoalsAgainst: 1, GoalDiff: -1, Points: 0, Rank: 4},
				3: {TeamID: 3, TeamName: "Liverpool", Played: 0, Points: 0, Rank: 2},
				4: {TeamID: 4, TeamName: "Manchester City", Played: 0, Points: 0, Rank: 3},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateStandings(teams, tt.matches)
			gotByID := indexStandings(got)

			for id, want := range tt.want {
				row, ok := gotByID[id]
				if !ok {
					t.Fatalf("team %d missing from standings", id)
				}
				assertStanding(t, want, row)
			}

			if len(gotByID) != len(teams) {
				t.Fatalf("expected %d standings rows, got %d", len(teams), len(gotByID))
			}
		})
	}
}

func playedMatch(id int64, homeID, awayID, homeGoals, awayGoals int) Match {
	hg, ag := homeGoals, awayGoals
	return Match{
		ID:         id,
		HomeTeamID: int64(homeID),
		AwayTeamID: int64(awayID),
		HomeGoals:  &hg,
		AwayGoals:  &ag,
		Status:     MatchStatusPlayed,
	}
}

func indexStandings(rows []Standing) map[int64]Standing {
	out := make(map[int64]Standing, len(rows))
	for _, r := range rows {
		out[r.TeamID] = r
	}
	return out
}

func assertStanding(t *testing.T, want, got Standing) {
	t.Helper()
	if got.TeamID != want.TeamID || got.TeamName != want.TeamName {
		t.Fatalf("identity: got %+v, want %+v", got, want)
	}
	if got.Played != want.Played || got.Won != want.Won || got.Drawn != want.Drawn || got.Lost != want.Lost {
		t.Fatalf("record: got %+v, want played=%d won=%d drawn=%d lost=%d", got, want.Played, want.Won, want.Drawn, want.Lost)
	}
	if got.GoalsFor != want.GoalsFor || got.GoalsAgainst != want.GoalsAgainst || got.GoalDiff != want.GoalDiff {
		t.Fatalf("goals: got %+v, want GF=%d GA=%d GD=%d", got, want.GoalsFor, want.GoalsAgainst, want.GoalDiff)
	}
	if got.Points != want.Points {
		t.Fatalf("points: got %d, want %d", got.Points, want.Points)
	}
	if want.Rank != 0 && got.Rank != want.Rank {
		t.Fatalf("rank: got %d, want %d (team %s)", got.Rank, want.Rank, got.TeamName)
	}
}
