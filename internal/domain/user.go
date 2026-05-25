package domain

import "time"

// Role identifies an authenticated user's authorization level.
type Role string

const (
	RoleSuperAdmin Role = "super_admin"
	RoleTeamAdmin  Role = "team_admin"
)

// User is a persisted account used for authentication.
// PasswordHash is for repository and auth services only — never serialize to API clients.
type User struct {
	ID           int64
	Email        string
	PasswordHash string
	Role         Role
	TeamID       *int64
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// UserPublic exposes safe user fields for API responses (no password hash).
type UserPublic struct {
	ID        int64  `json:"id"`
	Email     string `json:"email"`
	Role      Role   `json:"role"`
	TeamID    *int64 `json:"team_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Public returns API-safe user data without credentials.
func (u User) Public() UserPublic {
	return UserPublic{
		ID:        u.ID,
		Email:     u.Email,
		Role:      u.Role,
		TeamID:    u.TeamID,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// ValidRole reports whether role is a known value.
func ValidRole(role Role) bool {
	switch role {
	case RoleSuperAdmin, RoleTeamAdmin:
		return true
	default:
		return false
	}
}

// IsSuperAdmin reports whether the user has full league control.
func (u User) IsSuperAdmin() bool {
	return u.Role == RoleSuperAdmin
}

// IsTeamAdmin reports whether the user administers a single team.
func (u User) IsTeamAdmin() bool {
	return u.Role == RoleTeamAdmin
}
