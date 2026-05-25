package httpapi

import (
	"net/http"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/handler"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/ops"
	v1 "github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/v1"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// RouterOptions configures operational endpoints and dependencies.
type RouterOptions struct {
	Ops  ops.Handlers
	Auth service.AuthService
}

// NewRouter builds the HTTP router with middleware, health check, and v1 API routes.
func NewRouter(h handler.Handlers, opts RouterOptions) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(ops.MetricsMiddleware)

	r.Get("/health", health)
	r.Get("/ping", opts.Ops.Ping)
	r.Get("/healthz", opts.Ops.Healthz)
	r.Get("/version", opts.Ops.Version)
	r.Handle("/metrics", ops.MetricsHandler())

	registerStaticRoutes(r)

	r.Route("/api/v1", func(r chi.Router) {
		v1.RegisterRoutes(r, h, opts.Auth)
	})

	return r
}
