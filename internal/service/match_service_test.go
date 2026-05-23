package service

import (
	"context"
	"errors"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
)

func TestMatchService_ListMatches(t *testing.T) {
	matches := []domain.Match{
		{ID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2},
		{ID: 2, Week: 2, HomeTeamID: 2, AwayTeamID: 1},
	}
	svc := NewMatchService(
		&fakeMatchRepo{matches: matches},
		&fakeTeamRepo{},
		&fakeLeagueRepo{},
	)

	got, err := svc.ListMatches(context.Background())
	if err != nil {
		t.Fatalf("ListMatches: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(got))
	}
}

func TestMatchService_ListMatchesByWeek(t *testing.T) {
	matches := []domain.Match{
		{ID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2},
		{ID: 2, Week: 2, HomeTeamID: 2, AwayTeamID: 1},
	}
	svc := NewMatchService(
		&fakeMatchRepo{matches: matches},
		&fakeTeamRepo{},
		&fakeLeagueRepo{},
	)

	got, err := svc.ListMatchesByWeek(context.Background(), 1)
	if err != nil {
		t.Fatalf("ListMatchesByWeek: %v", err)
	}
	if len(got) != 1 || got[0].ID != 1 {
		t.Fatalf("unexpected week 1 matches: %+v", got)
	}
}

func TestMatchService_Weeks(t *testing.T) {
	matches := []domain.Match{
		{ID: 1, Week: 2},
		{ID: 2, Week: 1},
		{ID: 3, Week: 2},
	}
	svc := NewMatchService(
		&fakeMatchRepo{matches: matches},
		&fakeTeamRepo{},
		&fakeLeagueRepo{},
	)

	weeks, err := svc.Weeks(context.Background())
	if err != nil {
		t.Fatalf("Weeks: %v", err)
	}
	if len(weeks) != 2 || weeks[0] != 1 || weeks[1] != 2 {
		t.Fatalf("unexpected weeks: %v", weeks)
	}
}

func TestMatchService_EditMatchResult(t *testing.T) {
	teams := []domain.Team{
		{ID: 1, Name: "Arsenal"},
		{ID: 2, Name: "Chelsea"},
	}
	matches := []domain.Match{
		{ID: 5, Week: 1, HomeTeamID: 1, AwayTeamID: 2, Status: domain.MatchStatusScheduled},
	}
	matchRepo := &fakeMatchRepo{matches: matches}
	leagueRepo := &fakeLeagueRepo{state: domain.LeagueState{CurrentWeek: 1}}

	svc := NewMatchService(matchRepo, &fakeTeamRepo{teams: teams}, leagueRepo)

	updated, err := svc.EditMatchResult(context.Background(), 5, 2, 1)
	if err != nil {
		t.Fatalf("EditMatchResult: %v", err)
	}
	if !updated.IsPlayed() || *updated.HomeGoals != 2 || *updated.AwayGoals != 1 {
		t.Fatalf("unexpected updated match: %+v", updated)
	}
	if leagueRepo.state.CompletedWeeks != 1 {
		t.Fatalf("league state not updated: %+v", leagueRepo.state)
	}

	table := domain.CalculateStandings(teams, matchRepo.matches)
	if table[0].TeamName != "Arsenal" || table[0].Points != 3 {
		t.Fatalf("standings not recalculated: %+v", table)
	}
}

func TestMatchService_EditMatchResult_Validation(t *testing.T) {
	svc := NewMatchService(
		&fakeMatchRepo{matches: []domain.Match{{ID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2}}},
		&fakeTeamRepo{},
		&fakeLeagueRepo{},
	)

	tests := []struct {
		name      string
		matchID   int64
		homeGoals int
		awayGoals int
		wantErr   error
	}{
		{name: "invalid match id", matchID: 0, homeGoals: 1, awayGoals: 0, wantErr: ErrInvalidMatchID},
		{name: "negative home goals", matchID: 1, homeGoals: -1, awayGoals: 0, wantErr: ErrInvalidGoals},
		{name: "negative away goals", matchID: 1, homeGoals: 0, awayGoals: -2, wantErr: ErrInvalidGoals},
		{name: "match not found", matchID: 99, homeGoals: 1, awayGoals: 0, wantErr: repository.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.EditMatchResult(context.Background(), tt.matchID, tt.homeGoals, tt.awayGoals)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestMatchService_EditMatchResult_RecalculatesAfterChange(t *testing.T) {
	teams := []domain.Team{
		{ID: 1, Name: "Arsenal"},
		{ID: 2, Name: "Chelsea"},
	}
	hg, ag := 3, 0
	matches := []domain.Match{
		{
			ID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2,
			HomeGoals: &hg, AwayGoals: &ag, Status: domain.MatchStatusPlayed,
		},
	}
	matchRepo := &fakeMatchRepo{matches: matches}
	svc := NewMatchService(matchRepo, &fakeTeamRepo{teams: teams}, &fakeLeagueRepo{})

	before := domain.CalculateStandings(teams, matchRepo.matches)
	if before[0].Points != 3 {
		t.Fatalf("before edit: %+v", before)
	}

	if _, err := svc.EditMatchResult(context.Background(), 1, 0, 1); err != nil {
		t.Fatalf("EditMatchResult: %v", err)
	}

	after := domain.CalculateStandings(teams, matchRepo.matches)
	if after[0].TeamName != "Chelsea" || after[0].Points != 3 {
		t.Fatalf("standings after edit: %+v", after)
	}
}
