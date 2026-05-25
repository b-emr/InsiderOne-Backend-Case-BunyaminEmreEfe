package middleware

import (
	"errors"
	"net/http"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/authcontext"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/bearer"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/response"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
)

// Authenticate validates Authorization: Bearer <token> and stores the user on the request context.
func Authenticate(auth service.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if auth == nil {
				response.Error(w, http.StatusServiceUnavailable, "auth service not configured")
				return
			}

			token, err := bearer.Extract(r.Header.Get("Authorization"))
			if err != nil {
				response.Error(w, http.StatusUnauthorized, unauthorizedMessage(err))
				return
			}

			user, err := auth.ParseToken(token)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			ctx := authcontext.WithUser(r.Context(), user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireSuperAdmin allows only users with role super_admin.
func RequireSuperAdmin() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := authcontext.User(r.Context())
			if !ok {
				response.Error(w, http.StatusUnauthorized, service.ErrUnauthenticated.Error())
				return
			}
			if !user.IsSuperAdmin() {
				response.Error(w, http.StatusForbidden, service.ErrForbidden.Error())
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func unauthorizedMessage(err error) string {
	switch {
	case errors.Is(err, bearer.ErrMissing),
		errors.Is(err, bearer.ErrInvalidScheme),
		errors.Is(err, bearer.ErrEmptyToken):
		return err.Error()
	default:
		return "invalid or expired token"
	}
}

// UserFromContext is a convenience wrapper for handlers that need the authenticated user.
func UserFromContext(r *http.Request) (domain.User, bool) {
	return authcontext.User(r.Context())
}
