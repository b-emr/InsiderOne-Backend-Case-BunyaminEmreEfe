package service

import (
	"context"
	"errors"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/authcontext"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
)

// ErrUnauthenticated is returned when an operation requires a logged-in user.
var ErrUnauthenticated = errors.New("authentication required")

// ErrForbidden is returned when the user is authenticated but not allowed to perform the action.
var ErrForbidden = errors.New("forbidden")

// ActorFromContext returns the authenticated user attached by JWT middleware.
func ActorFromContext(ctx context.Context) (domain.User, error) {
	user, ok := authcontext.User(ctx)
	if !ok {
		return domain.User{}, ErrUnauthenticated
	}
	return user, nil
}

// AuthorizeTeamUpdate enforces team strength edit rules.
// super_admin may update any team; team_admin only their own team_id.
func AuthorizeTeamUpdate(actor domain.User, teamID int64) error {
	if actor.IsSuperAdmin() {
		return nil
	}
	if actor.IsTeamAdmin() && actor.TeamID != nil && *actor.TeamID == teamID {
		return nil
	}
	return ErrForbidden
}

// AuthorizeSuperAdmin restricts league control actions to super_admin.
func AuthorizeSuperAdmin(actor domain.User) error {
	if actor.IsSuperAdmin() {
		return nil
	}
	return ErrForbidden
}
