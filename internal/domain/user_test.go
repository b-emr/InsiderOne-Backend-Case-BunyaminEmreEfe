package domain

import "testing"

func TestValidRole(t *testing.T) {
	tests := []struct {
		role Role
		want bool
	}{
		{RoleSuperAdmin, true},
		{RoleTeamAdmin, true},
		{Role("admin"), false},
		{Role(""), false},
	}
	for _, tt := range tests {
		if got := ValidRole(tt.role); got != tt.want {
			t.Errorf("ValidRole(%q) = %v, want %v", tt.role, got, tt.want)
		}
	}
}

func TestUser_Public_omitsPasswordHash(t *testing.T) {
	teamID := int64(2)
	u := User{
		ID:           1,
		Email:        "test@league.local",
		PasswordHash: "secret-hash",
		Role:         RoleTeamAdmin,
		TeamID:       &teamID,
	}
	pub := u.Public()
	if pub.Email != u.Email || pub.Role != u.Role || pub.TeamID == nil || *pub.TeamID != 2 {
		t.Fatalf("Public() = %+v", pub)
	}
}

func TestUser_roleHelpers(t *testing.T) {
	super := User{Role: RoleSuperAdmin}
	if !super.IsSuperAdmin() || super.IsTeamAdmin() {
		t.Fatal("super_admin helpers")
	}
	team := User{Role: RoleTeamAdmin}
	if team.IsSuperAdmin() || !team.IsTeamAdmin() {
		t.Fatal("team_admin helpers")
	}
}
