package service

import (
	"context"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

func TestLeagueService_Reset_UsesScheduleSeed(t *testing.T) {
	teams := []domain.Team{
		{ID: 1, Name: "Arsenal"},
		{ID: 2, Name: "Chelsea"},
		{ID: 3, Name: "Liverpool"},
		{ID: 4, Name: "Manchester City"},
	}

	var capturedSeed int64
	leagueRepo := &fakeLeagueRepo{
		replaceFn: func(got []domain.Team, seed int64) error {
			capturedSeed = seed
			if len(got) != domain.TeamCount {
				t.Fatalf("expected %d teams, got %d", domain.TeamCount, len(got))
			}
			fixtures, err := domain.GenerateSchedule(got, seed)
			if err != nil {
				return err
			}
			return domain.ValidateSchedule(fixtures)
		},
	}

	svc := NewLeagueService(
		&fakeTeamRepo{teams: teams},
		&fakeMatchRepo{},
		leagueRepo,
		&fakeSimulator{},
		12345,
	)

	if err := svc.Reset(context.Background()); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	if capturedSeed != 12345 {
		t.Fatalf("expected seed 12345, got %d", capturedSeed)
	}
}
