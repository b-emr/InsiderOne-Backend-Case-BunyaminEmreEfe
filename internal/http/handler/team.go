package handler

import (
	"errors"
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

// GetByID handles GET /api/v1/teams/{id}.
func (h TeamHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	if h.team == nil {
		response.Error(w, http.StatusServiceUnavailable, "team service not configured")
		return
	}

	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid team id")
		return
	}

	details, err := h.team.GetDetails(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidTeamID):
			response.Error(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, repository.ErrNotFound):
			response.Error(w, http.StatusNotFound, "team not found")
		default:
			response.Error(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	response.JSON(w, http.StatusOK, response.TeamDetailFromService(details))
}
