package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/domain"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/response"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
	"github.com/go-chi/chi/v5"
)

// MatchHandler exposes match query and edit endpoints.
type MatchHandler struct {
	match service.MatchService
}

// List handles GET /api/v1/matches.
func (h MatchHandler) List(w http.ResponseWriter, r *http.Request) {
	if h.match == nil {
		response.Error(w, http.StatusServiceUnavailable, "match service not configured")
		return
	}
	matches, err := h.match.List(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, matches)
}

// Weeks handles GET /api/v1/weeks.
func (h MatchHandler) Weeks(w http.ResponseWriter, r *http.Request) {
	if h.match == nil {
		response.Error(w, http.StatusServiceUnavailable, "match service not configured")
		return
	}
	weeks, err := h.match.Weeks(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, weeks)
}

// ListByWeek handles GET /api/v1/weeks/{week}/matches.
func (h MatchHandler) ListByWeek(w http.ResponseWriter, r *http.Request) {
	if h.match == nil {
		response.Error(w, http.StatusServiceUnavailable, "match service not configured")
		return
	}
	week, err := strconv.Atoi(chi.URLParam(r, "week"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid week")
		return
	}
	matches, err := h.match.ListByWeek(r.Context(), week)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, matches)
}

type updateMatchRequest struct {
	HomeGoals int `json:"home_goals"`
	AwayGoals int `json:"away_goals"`
}

// Update handles PUT /api/v1/matches/{id}.
func (h MatchHandler) Update(w http.ResponseWriter, r *http.Request) {
	if h.match == nil {
		response.Error(w, http.StatusServiceUnavailable, "match service not configured")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid match id")
		return
	}
	var req updateMatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	match, err := h.match.UpdateResult(r.Context(), id, domain.Score{
		HomeGoals: req.HomeGoals,
		AwayGoals: req.AwayGoals,
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, match)
}
