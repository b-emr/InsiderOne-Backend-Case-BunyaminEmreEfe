package handler

import (
	"net/http"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/response"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
)

// PredictionHandler exposes championship prediction endpoints.
type PredictionHandler struct {
	league     service.LeagueService
	prediction service.PredictionService
}

// Championship handles GET /api/v1/predictions.
func (h PredictionHandler) Championship(w http.ResponseWriter, r *http.Request) {
	if h.prediction == nil {
		response.Error(w, http.StatusServiceUnavailable, "prediction service not configured")
		return
	}
	predictions, err := h.prediction.Championship(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, predictions)
}
