package handler

import (
	"net/http"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/response"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
)

// LeagueHandler exposes league lifecycle endpoints.
type LeagueHandler struct {
	league service.LeagueService
	ui     service.LeagueUIService
}

// Reset handles POST /api/v1/league/reset.
func (h LeagueHandler) Reset(w http.ResponseWriter, r *http.Request) {
	if h.league == nil {
		response.Error(w, http.StatusServiceUnavailable, "league service not configured")
		return
	}
	if err := h.league.Reset(r.Context()); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "reset"})
}

// State handles GET /api/v1/league/state.
func (h LeagueHandler) State(w http.ResponseWriter, r *http.Request) {
	if h.ui == nil {
		response.Error(w, http.StatusServiceUnavailable, "league ui service not configured")
		return
	}
	agg, err := h.ui.AggregateState(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, response.LeagueStateFromAggregate(agg))
}

// Table handles GET /api/v1/league/table.
func (h LeagueHandler) Table(w http.ResponseWriter, r *http.Request) {
	if h.league == nil {
		response.Error(w, http.StatusServiceUnavailable, "league service not configured")
		return
	}
	table, err := h.league.Table(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, table)
}

// PlayNextWeek handles POST /api/v1/league/play-next-week.
func (h LeagueHandler) PlayNextWeek(w http.ResponseWriter, r *http.Request) {
	if h.league == nil {
		response.Error(w, http.StatusServiceUnavailable, "league service not configured")
		return
	}
	matches, err := h.league.PlayNextWeek(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, matches)
}

// PlayAll handles POST /api/v1/league/play-all.
func (h LeagueHandler) PlayAll(w http.ResponseWriter, r *http.Request) {
	if h.league == nil {
		response.Error(w, http.StatusServiceUnavailable, "league service not configured")
		return
	}
	matches, err := h.league.PlayAll(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, matches)
}
