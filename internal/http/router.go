package httpapi

import (
	"net/http"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/handler"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter builds the API router with all v1 routes registered.
func NewRouter(h handler.Handlers) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/league", func(r chi.Router) {
			r.Post("/reset", h.League.Reset)
			r.Get("/table", h.League.Table)
			r.Post("/play-next-week", h.League.PlayNextWeek)
			r.Post("/play-all", h.League.PlayAll)
		})

		r.Get("/matches", h.Match.List)
		r.Get("/weeks", h.Match.Weeks)
		r.Get("/weeks/{week}/matches", h.Match.ListByWeek)
		r.Put("/matches/{id}", h.Match.Update)

		r.Get("/predictions", h.Prediction.Championship)
	})

	return r
}
