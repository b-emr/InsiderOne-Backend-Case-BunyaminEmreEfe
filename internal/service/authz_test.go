package service

import (
	"context"
	"errors"
	"testing"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/authcontext"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

func TestAuthorizeTeamUpdate(t *testing.T) {
	team1 := int64(1)
	team2 := int64(2)

	tests := []struct {
		name    string
		actor   domain.User
		teamID  int64
		wantErr error
	}{
		{
			name:    "super_admin any team",
			actor:   domain.User{Role: domain.RoleSuperAdmin},
			teamID:  team2,
			wantErr: nil,
		},
		{
			name:    "team_admin own team",
			actor:   domain.User{Role: domain.RoleTeamAdmin, TeamID: &team1},
			teamID:  team1,
			wantErr: nil,
		},
		{
			name:    "team_admin other team",
			actor:   domain.User{Role: domain.RoleTeamAdmin, TeamID: &team1},
			teamID:  team2,
			wantErr: ErrForbidden,
		},
		{
			name:    "team_admin missing team_id",
			actor:   domain.User{Role: domain.RoleTeamAdmin},
			teamID:  team1,
			wantErr: ErrForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := AuthorizeTeamUpdate(tt.actor, tt.teamID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("AuthorizeTeamUpdate() err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestTeamService_UpdateStrength_Authorization(t *testing.T) {
	teams := testTeams()
	team1 := int64(1)
	svc := NewTeamService(
		&fakeTeamRepo{teams: teams},
		&stubLeagueTable{table: domain.CalculateStandings(teams, nil)},
		&stubMatchList{},
	)

	t.Run("unauthenticated", func(t *testing.T) {
		_, err := svc.UpdateStrength(context.Background(), 1, 50, 50)
		if !errors.Is(err, ErrUnauthenticated) {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("team_admin own team", func(t *testing.T) {
		ctx := authcontext.WithUser(context.Background(), domain.User{
			Role: domain.RoleTeamAdmin, TeamID: &team1,
		})
		_, err := svc.UpdateStrength(ctx, 1, 55, 55)
		if err != nil {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("team_admin other team", func(t *testing.T) {
		ctx := authcontext.WithUser(context.Background(), domain.User{
			Role: domain.RoleTeamAdmin, TeamID: &team1,
		})
		_, err := svc.UpdateStrength(ctx, 2, 55, 55)
		if !errors.Is(err, ErrForbidden) {
			t.Fatalf("err = %v", err)
		}
	})
}
