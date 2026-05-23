package httpapi

import (
	"net/http"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/handler"
	v1 "github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/v1"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter builds the HTTP router with middleware, health check, and v1 API routes.
func NewRouter(h handler.Handlers) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", health)

	registerStaticRoutes(r)

	r.Route("/api/v1", func(r chi.Router) {
		v1.RegisterRoutes(r, h)
	})

	return r
}
