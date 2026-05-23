package service

import (
	"context"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

func testTeams() []domain.Team {
	return []domain.Team{
		{ID: 1, Name: "Arsenal"},
		{ID: 2, Name: "Chelsea"},
		{ID: 3, Name: "Liverpool"},
		{ID: 4, Name: "Manchester City"},
	}
}

func playedMatch(id int64, week int, home, away int64) domain.Match {
	hg, ag := 2, 1
	return domain.Match{
		ID:         id,
		Week:       week,
		HomeTeamID: home,
		AwayTeamID: away,
		HomeGoals:  &hg,
		AwayGoals:  &ag,
		Status:     domain.MatchStatusPlayed,
	}
}

func TestLeagueService_Reset_ClearsStandings(t *testing.T) {
	teams := testTeams()
	matches := []domain.Match{
		playedMatch(1, 1, 1, 2),
		playedMatch(2, 1, 3, 4),
	}
	matchRepo := &fakeMatchRepo{matches: matches}
	leagueRepo := &fakeLeagueRepo{
		state: domain.LeagueState{CurrentWeek: 2, CompletedWeeks: 1, IsComplete: false},
		replaceFn: func(_ []domain.Team, _ int64) error {
			t.Fatal("ReplaceFixtures should not run when 12 fixtures exist")
			return nil
		},
	}

	// Pad to 12 matches so preserve path is used.
	for id := int64(3); id <= domain.TotalMatches; id++ {
		matchRepo.matches = append(matchRepo.matches, domain.Match{
			ID:         id,
			Week:       int((id-1)/domain.MatchesPerWeek) + 1,
			HomeTeamID: 1,
			AwayTeamID: 2,
			Status:     domain.MatchStatusScheduled,
		})
	}
	if len(matchRepo.matches) != domain.TotalMatches {
		t.Fatalf("fixture count: %d", len(matchRepo.matches))
	}

	svc := NewLeagueService(&fakeTeamRepo{teams: teams}, matchRepo, leagueRepo, &fakeSimulator{}, 42)
	if err := svc.Reset(context.Background()); err != nil {
		t.Fatalf("Reset: %v", err)
	}

	table, err := svc.Table(context.Background())
	if err != nil {
		t.Fatalf("Table: %v", err)
	}
	if len(table) != domain.TeamCount {
		t.Fatalf("expected %d standings rows, got %d", domain.TeamCount, len(table))
	}
	for _, row := range table {
		if row.Played != 0 || row.Won != 0 || row.Drawn != 0 || row.Lost != 0 ||
			row.GoalsFor != 0 || row.GoalsAgainst != 0 || row.GoalDiff != 0 || row.Points != 0 {
			t.Fatalf("expected zeroed row, got %+v", row)
		}
	}
}

func TestLeagueService_Reset_InitialLeagueState(t *testing.T) {
	teams := testTeams()
	matchRepo := &fakeMatchRepo{matches: make([]domain.Match, domain.TotalMatches)}
	leagueRepo := &fakeLeagueRepo{
		state: domain.LeagueState{CurrentWeek: 7, CompletedWeeks: 6, IsComplete: true},
	}

	svc := NewLeagueService(&fakeTeamRepo{teams: teams}, matchRepo, leagueRepo, &fakeSimulator{}, 1)
	if err := svc.Reset(context.Background()); err != nil {
		t.Fatalf("Reset: %v", err)
	}

	state, err := svc.State(context.Background())
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if state.CurrentWeek != 1 || state.CompletedWeeks != 0 || state.IsComplete {
		t.Fatalf("expected initial state, got %+v", state)
	}
}

func TestLeagueService_Reset_PredictionsUnavailableBeforeWeek4(t *testing.T) {
	teams := testTeams()
	matches := make([]domain.Match, domain.TotalMatches)
	for i := range matches {
		matches[i] = domain.Match{
			ID:         int64(i + 1),
			Week:       i/domain.MatchesPerWeek + 1,
			HomeTeamID: 1,
			AwayTeamID: 2,
			Status:     domain.MatchStatusScheduled,
		}
	}

	leagueSvc := NewLeagueService(
		&fakeTeamRepo{teams: teams},
		&fakeMatchRepo{matches: matches},
		&fakeLeagueRepo{state: domain.LeagueState{CurrentWeek: 5, CompletedWeeks: 4}},
		&fakeSimulator{},
		1,
	)
	if err := leagueSvc.Reset(context.Background()); err != nil {
		t.Fatalf("Reset: %v", err)
	}

	composer := NewLeagueUIComposer(
		leagueSvc,
		NewMatchService(&fakeMatchRepo{matches: matches}, &fakeTeamRepo{teams: teams}, &fakeLeagueRepo{}),
		&stubPredictionService{},
	)

	agg, err := composer.AggregateState(context.Background())
	if err != nil {
		t.Fatalf("AggregateState: %v", err)
	}
	if agg.CurrentWeek >= 4 && agg.PredictionsAvailable {
		t.Fatal("predictions should not be available before week 4 after reset")
	}
	if agg.CurrentWeek != 1 {
		t.Fatalf("expected week 1, got %d", agg.CurrentWeek)
	}
	if agg.PredictionsAvailable {
		t.Fatal("predictions should be unavailable at season start")
	}
	if agg.Champion != nil {
		t.Fatal("champion should be nil after reset")
	}
}

func TestLeagueService_Reset_RegeneratesWhenFixtureCountWrong(t *testing.T) {
	teams := testTeams()
	matchRepo := &fakeMatchRepo{matches: []domain.Match{
		{ID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2, Status: domain.MatchStatusPlayed},
	}}
	var replaced bool
	leagueRepo := &fakeLeagueRepo{
		replaceFn: func(got []domain.Team, seed int64) error {
			replaced = true
			if seed != 77 {
				t.Fatalf("seed = %d", seed)
			}
			if len(got) != domain.TeamCount {
				t.Fatalf("teams = %d", len(got))
			}
			matchRepo.matches = make([]domain.Match, domain.TotalMatches)
			for i := range matchRepo.matches {
				matchRepo.matches[i] = domain.Match{
					ID:         int64(i + 1),
					Week:       i/domain.MatchesPerWeek + 1,
					HomeTeamID: 1,
					AwayTeamID: 2,
					Status:     domain.MatchStatusScheduled,
				}
			}
			return nil
		},
	}

	svc := NewLeagueService(&fakeTeamRepo{teams: teams}, matchRepo, leagueRepo, &fakeSimulator{}, 77)
	if err := svc.Reset(context.Background()); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	if !replaced {
		t.Fatal("expected ReplaceFixtures when fixture count is not 12")
	}
	if len(matchRepo.matches) != domain.TotalMatches {
		t.Fatalf("fixture count after replace: %d", len(matchRepo.matches))
	}
}

func TestLeagueService_Reset_ClearsAllMatchResults(t *testing.T) {
	hg, ag := 3, 1
	matches := make([]domain.Match, domain.TotalMatches)
	for i := range matches {
		matches[i] = domain.Match{
			ID:         int64(i + 1),
			Week:       i/domain.MatchesPerWeek + 1,
			HomeTeamID: 1,
			AwayTeamID: 2,
			HomeGoals:  &hg,
			AwayGoals:  &ag,
			Status:     domain.MatchStatusPlayed,
		}
	}

	matchRepo := &fakeMatchRepo{matches: matches}
	svc := NewLeagueService(
		&fakeTeamRepo{teams: testTeams()},
		matchRepo,
		&fakeLeagueRepo{},
		&fakeSimulator{},
		1,
	)

	if err := svc.Reset(context.Background()); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	for _, m := range matchRepo.matches {
		if m.IsPlayed() || m.HomeGoals != nil || m.AwayGoals != nil {
			t.Fatalf("match %d not cleared: %+v", m.ID, m)
		}
		if m.Status != domain.MatchStatusScheduled {
			t.Fatalf("match %d status = %s", m.ID, m.Status)
		}
	}
}
