package service

import (
	"context"
	"errors"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/simulation"
)

type fakeTeamRepo struct {
	teams []domain.Team
}

func testTeams() []domain.Team {
	return []domain.Team{
		{ID: 1, Name: "Arsenal", Strength: domain.TeamStrength{AttackPower: 80, DefensePower: 73}},
		{ID: 2, Name: "Chelsea", Strength: domain.TeamStrength{AttackPower: 75, DefensePower: 75}},
		{ID: 3, Name: "Liverpool", Strength: domain.TeamStrength{AttackPower: 78, DefensePower: 75}},
		{ID: 4, Name: "Manchester City", Strength: domain.TeamStrength{AttackPower: 83, DefensePower: 70}},
	}
}

func (f *fakeTeamRepo) List(context.Context) ([]domain.Team, error) {
	out := make([]domain.Team, len(f.teams))
	copy(out, f.teams)
	return out, nil
}

func (f *fakeTeamRepo) GetByID(_ context.Context, id int64) (domain.Team, error) {
	for _, t := range f.teams {
		if t.ID == id {
			return t, nil
		}
	}
	return domain.Team{}, repository.ErrNotFound
}

func (f *fakeTeamRepo) UpdateStrength(_ context.Context, id int64, attackPower, defensePower float64) (domain.Team, error) {
	for i, t := range f.teams {
		if t.ID != id {
			continue
		}
		f.teams[i].Strength.AttackPower = attackPower
		f.teams[i].Strength.DefensePower = defensePower
		return f.teams[i], nil
	}
	return domain.Team{}, repository.ErrNotFound
}

type fakeMatchRepo struct {
	matches []domain.Match
}

func (f *fakeMatchRepo) List(context.Context) ([]domain.Match, error) {
	out := make([]domain.Match, len(f.matches))
	copy(out, f.matches)
	return out, nil
}

func (f *fakeMatchRepo) ListByWeek(_ context.Context, week int) ([]domain.Match, error) {
	var out []domain.Match
	for _, m := range f.matches {
		if m.Week == week {
			out = append(out, m)
		}
	}
	return out, nil
}

func (f *fakeMatchRepo) GetByID(_ context.Context, id int64) (domain.Match, error) {
	for _, m := range f.matches {
		if m.ID == id {
			return m, nil
		}
	}
	return domain.Match{}, repository.ErrNotFound
}

func (f *fakeMatchRepo) UpdateResult(_ context.Context, id int64, score domain.Score) (domain.Match, error) {
	for i, m := range f.matches {
		if m.ID != id {
			continue
		}
		hg, ag := score.HomeGoals, score.AwayGoals
		f.matches[i].HomeGoals = &hg
		f.matches[i].AwayGoals = &ag
		f.matches[i].Status = domain.MatchStatusPlayed
		updated := f.matches[i]
		return updated, nil
	}
	return domain.Match{}, repository.ErrNotFound
}

func (f *fakeMatchRepo) ResetAll(context.Context) error {
	for i := range f.matches {
		f.matches[i].HomeGoals = nil
		f.matches[i].AwayGoals = nil
		f.matches[i].Status = domain.MatchStatusScheduled
	}
	return nil
}

func (f *fakeMatchRepo) Count(context.Context) (int, error) {
	return len(f.matches), nil
}

type fakeLeagueRepo struct {
	state     domain.LeagueState
	replaceFn func(teams []domain.Team, seed int64) error
}

func (f *fakeLeagueRepo) GetState(context.Context) (domain.LeagueState, error) {
	return f.state, nil
}

func (f *fakeLeagueRepo) SaveState(_ context.Context, state domain.LeagueState) error {
	f.state = state
	return nil
}

func (f *fakeLeagueRepo) SeedFixtures(context.Context, []domain.Team, int64) error {
	return nil
}

func (f *fakeLeagueRepo) ReplaceFixtures(_ context.Context, teams []domain.Team, seed int64) error {
	if f.replaceFn != nil {
		return f.replaceFn(teams, seed)
	}
	return nil
}

func (f *fakeLeagueRepo) ResetLeagueState(context.Context) error {
	f.state = domain.LeagueState{CurrentWeek: domain.InitialWeek, CompletedWeeks: 0, IsComplete: false}
	return nil
}

type fakeSimulator struct {
	fn func(ctx context.Context, home, away domain.Team, seed int64) domain.Score
}

func (f *fakeSimulator) Simulate(ctx context.Context, home, away domain.Team, seed int64) domain.Score {
	if f.fn != nil {
		return f.fn(ctx, home, away, seed)
	}
	return domain.Score{HomeGoals: 1, AwayGoals: 0}
}

func TestLeagueService_Table(t *testing.T) {
	teams := []domain.Team{
		{ID: 1, Name: "Arsenal"},
		{ID: 2, Name: "Chelsea"},
	}
	hg, ag := 2, 1
	matches := []domain.Match{
		{
			ID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2,
			HomeGoals: &hg, AwayGoals: &ag, Status: domain.MatchStatusPlayed,
		},
	}

	svc := NewLeagueService(
		&fakeTeamRepo{teams: teams},
		&fakeMatchRepo{matches: matches},
		&fakeLeagueRepo{},
		&fakeSimulator{},
		42,
	)

	table, err := svc.Table(context.Background())
	if err != nil {
		t.Fatalf("Table: %v", err)
	}
	if len(table) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(table))
	}
	if table[0].TeamName != "Arsenal" || table[0].Points != 3 {
		t.Fatalf("leader: %+v", table[0])
	}
}

func TestLeagueService_PlayNextWeek(t *testing.T) {
	teams := []domain.Team{
		{ID: 1, Name: "Arsenal"},
		{ID: 2, Name: "Chelsea"},
		{ID: 3, Name: "Liverpool"},
	}
	matches := []domain.Match{
		{ID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2, Status: domain.MatchStatusScheduled},
		{ID: 2, Week: 1, HomeTeamID: 3, AwayTeamID: 2, Status: domain.MatchStatusScheduled},
		{ID: 3, Week: 2, HomeTeamID: 1, AwayTeamID: 3, Status: domain.MatchStatusScheduled},
	}
	matchRepo := &fakeMatchRepo{matches: matches}
	leagueRepo := &fakeLeagueRepo{state: domain.LeagueState{CurrentWeek: 1}}

	svc := NewLeagueService(
		&fakeTeamRepo{teams: teams},
		matchRepo,
		leagueRepo,
		&fakeSimulator{},
		100,
	)

	played, err := svc.PlayNextWeek(context.Background())
	if err != nil {
		t.Fatalf("PlayNextWeek: %v", err)
	}
	if len(played) != 2 {
		t.Fatalf("expected 2 matches played in week 1, got %d", len(played))
	}
	for _, m := range played {
		if m.Week != 1 || !m.IsPlayed() {
			t.Fatalf("unexpected match: %+v", m)
		}
	}
	if leagueRepo.state.CompletedWeeks != 1 || leagueRepo.state.CurrentWeek != 1 {
		t.Fatalf("state after week 1: %+v", leagueRepo.state)
	}

	table, err := svc.Table(context.Background())
	if err != nil {
		t.Fatalf("Table: %v", err)
	}
	if table[0].Played == 0 {
		t.Fatalf("standings not updated: %+v", table)
	}
}

func TestLeagueService_PlayAll(t *testing.T) {
	teams := testTeams()
	matchRepo := &fakeMatchRepo{matches: scheduledFixturesFromSeed(t, 5)}

	svc := NewLeagueService(
		&fakeTeamRepo{teams: teams},
		matchRepo,
		&fakeLeagueRepo{},
		&fakeSimulator{},
		7,
	)

	played, err := svc.PlayAll(context.Background())
	if err != nil {
		t.Fatalf("PlayAll: %v", err)
	}
	if len(played) != domain.TotalMatches {
		t.Fatalf("expected %d matches, got %d", domain.TotalMatches, len(played))
	}
	for _, m := range matchRepo.matches {
		if !m.IsPlayed() {
			t.Fatalf("match %d still unplayed", m.ID)
		}
	}
}

func TestLeagueService_PlayNextWeek_NoUnplayed(t *testing.T) {
	hg, ag := 1, 0
	matches := scheduledFixturesFromSeed(t, 3)
	for i := range matches {
		matches[i].HomeGoals = &hg
		matches[i].AwayGoals = &ag
		matches[i].Status = domain.MatchStatusPlayed
	}
	svc := NewLeagueService(
		&fakeTeamRepo{teams: testTeams()},
		&fakeMatchRepo{matches: matches},
		&fakeLeagueRepo{},
		&fakeSimulator{},
		1,
	)

	_, err := svc.PlayNextWeek(context.Background())
	if !errors.Is(err, ErrNoUnplayedWeeks) {
		t.Fatalf("expected ErrNoUnplayedWeeks, got %v", err)
	}
}

func TestLeagueService_Reset(t *testing.T) {
	teams := testTeams()
	matches := scheduledFixturesFromSeed(t, 99)
	hg, ag := 2, 0
	matches[0].HomeGoals = &hg
	matches[0].AwayGoals = &ag
	matches[0].Status = domain.MatchStatusPlayed

	matchRepo := &fakeMatchRepo{matches: matches}
	leagueRepo := &fakeLeagueRepo{
		state: domain.LeagueState{CurrentWeek: 3, CompletedWeeks: 2, IsComplete: false},
	}

	svc := NewLeagueService(
		&fakeTeamRepo{teams: teams},
		matchRepo,
		leagueRepo,
		&fakeSimulator{},
		99,
	)

	if err := svc.Reset(context.Background()); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	if matchRepo.matches[0].IsPlayed() {
		t.Fatal("match should be scheduled after reset")
	}
	if leagueRepo.state.CompletedWeeks != 0 || leagueRepo.state.CurrentWeek != 0 {
		t.Fatalf("league state: %+v", leagueRepo.state)
	}
}

func TestLeagueService_DeterministicSimulation(t *testing.T) {
	teams := testTeams()
	matches := []domain.Match{
		{ID: 10, Week: 1, HomeTeamID: 1, AwayTeamID: 2, Status: domain.MatchStatusScheduled},
		{ID: 11, Week: 1, HomeTeamID: 3, AwayTeamID: 4, Status: domain.MatchStatusScheduled},
	}

	var seeds []int64
	sim := &fakeSimulator{fn: func(_ context.Context, _, _ domain.Team, seed int64) domain.Score {
		seeds = append(seeds, seed)
		return domain.Score{HomeGoals: int(seed % 3), AwayGoals: 0}
	}}

	svc := NewLeagueService(
		&fakeTeamRepo{teams: teams},
		&fakeMatchRepo{matches: matches},
		&fakeLeagueRepo{},
		sim,
		42,
	)

	played, err := svc.PlayNextWeek(context.Background())
	if err != nil {
		t.Fatalf("PlayNextWeek: %v", err)
	}
	if len(played) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(played))
	}
	if len(seeds) != 2 || seeds[0] != matchSeed(42, 10) || seeds[1] != matchSeed(42, 11) {
		t.Fatalf("expected seeds [%d, %d], got %v", matchSeed(42, 10), matchSeed(42, 11), seeds)
	}

	// Replay with same seed produces same score.
	matchRepo := &fakeMatchRepo{matches: []domain.Match{
		{ID: 10, Week: 1, HomeTeamID: 1, AwayTeamID: 2, Status: domain.MatchStatusScheduled},
		{ID: 11, Week: 1, HomeTeamID: 3, AwayTeamID: 4, Status: domain.MatchStatusScheduled},
	}}
	svc2 := NewLeagueService(&fakeTeamRepo{teams: teams}, matchRepo, &fakeLeagueRepo{}, sim, 42)
	played1, _ := svc2.PlayNextWeek(context.Background())

	matchRepo2 := &fakeMatchRepo{matches: []domain.Match{
		{ID: 10, Week: 1, HomeTeamID: 1, AwayTeamID: 2, Status: domain.MatchStatusScheduled},
		{ID: 11, Week: 1, HomeTeamID: 3, AwayTeamID: 4, Status: domain.MatchStatusScheduled},
	}}
	svc3 := NewLeagueService(&fakeTeamRepo{teams: teams}, matchRepo2, &fakeLeagueRepo{}, sim, 42)
	played2, _ := svc3.PlayNextWeek(context.Background())

	if *played1[0].HomeGoals != *played2[0].HomeGoals || *played1[0].AwayGoals != *played2[0].AwayGoals {
		t.Fatalf("non-deterministic scores: %+v vs %+v", played1[0], played2[0])
	}
}

func TestLeagueService_Table_IgnoresUnplayed(t *testing.T) {
	teams := []domain.Team{{ID: 1, Name: "Arsenal"}, {ID: 2, Name: "Chelsea"}}
	matches := []domain.Match{
		{ID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2, Status: domain.MatchStatusScheduled},
	}
	svc := NewLeagueService(
		&fakeTeamRepo{teams: teams},
		&fakeMatchRepo{matches: matches},
		&fakeLeagueRepo{},
		&fakeSimulator{},
		1,
	)

	table, err := svc.Table(context.Background())
	if err != nil {
		t.Fatalf("Table: %v", err)
	}
	for _, row := range table {
		if row.Played != 0 || row.Points != 0 {
			t.Fatalf("unplayed match affected table: %+v", row)
		}
	}
}

// Ensure fakeSimulator implements simulation.Simulator.
var _ simulation.Simulator = (*fakeSimulator)(nil)
