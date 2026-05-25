package v1

import (
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/handler"
	"github.com/go-chi/chi/v5"
)

// RegisterRoutes mounts all v1 API endpoints on the router.
func RegisterRoutes(r chi.Router, h handler.Handlers) {
	r.Route("/auth", func(r chi.Router) {
		r.Post("/login", h.Auth.Login)
		r.Get("/me", h.Auth.Me)
	})

	r.Route("/league", func(r chi.Router) {
		r.Post("/reset", h.League.Reset)
		r.Get("/state", h.League.State)
		r.Get("/table", h.League.Table)
		r.Post("/play-next-week", h.League.PlayNextWeek)
		r.Post("/play-all", h.League.PlayAll)
	})

	r.Get("/matches", h.Match.List)
	r.Get("/weeks", h.Match.Weeks)
	r.Get("/weeks/{week}/matches", h.Match.ListByWeek)
	r.Put("/matches/{id}", h.Match.Update)

	r.Get("/predictions", h.Prediction.Championship)

	r.Get("/teams/{id}", h.Team.GetByID)
	r.Put("/teams/{id}", h.Team.Update)
}
