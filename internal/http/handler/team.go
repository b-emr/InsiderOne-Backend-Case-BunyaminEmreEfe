package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/response"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
	"github.com/go-chi/chi/v5"
)

// TeamHandler exposes team detail endpoints.
type TeamHandler struct {
	team service.TeamService
}

type updateTeamRequest struct {
	AttackPower  *float64 `json:"attack_power"`
	DefensePower *float64 `json:"defense_power"`
}

// GetByID handles GET /api/v1/teams/{id}.
func (h TeamHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	if h.team == nil {
		response.Error(w, http.StatusServiceUnavailable, "team service not configured")
		return
	}

	id, err := parseTeamID(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	details, err := h.team.GetDetails(r.Context(), id)
	if err != nil {
		writeTeamError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, response.TeamDetailFromService(details))
}

// Update handles PUT /api/v1/teams/{id}.
func (h TeamHandler) Update(w http.ResponseWriter, r *http.Request) {
	if h.team == nil {
		response.Error(w, http.StatusServiceUnavailable, "team service not configured")
		return
	}

	id, err := parseTeamID(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	attackPower, defensePower, err := decodeUpdateTeamRequest(r.Body)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	details, err := h.team.UpdateStrength(r.Context(), id, attackPower, defensePower)
	if err != nil {
		writeTeamError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, response.TeamDetailFromService(details))
}

func parseTeamID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, service.ErrInvalidTeamID
	}
	return id, nil
}

func decodeUpdateTeamRequest(body io.Reader) (float64, float64, error) {
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()

	var req updateTeamRequest
	if err := dec.Decode(&req); err != nil {
		if errors.Is(err, io.EOF) {
			return 0, 0, service.ErrMissingTeamStrengthFields
		}
		return 0, 0, service.ErrUnsupportedTeamFields
	}
	if req.AttackPower == nil || req.DefensePower == nil {
		return 0, 0, service.ErrMissingTeamStrengthFields
	}
	return *req.AttackPower, *req.DefensePower, nil
}

func writeTeamError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidTeamID),
		errors.Is(err, service.ErrInvalidAttackPower),
		errors.Is(err, service.ErrInvalidDefensePower),
		errors.Is(err, service.ErrUnsupportedTeamFields),
		errors.Is(err, service.ErrMissingTeamStrengthFields):
		response.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrUnauthenticated):
		response.Error(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, service.ErrForbidden):
		response.Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, repository.ErrNotFound):
		response.Error(w, http.StatusNotFound, "team not found")
	default:
		response.Error(w, http.StatusInternalServerError, err.Error())
	}
}
