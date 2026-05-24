package ops

import (
	"context"
	"net/http"
	"time"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/response"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/version"
)

// DBPing checks database connectivity when configured.
type DBPing func(ctx context.Context) error

// Handlers exposes operational HTTP endpoints.
type Handlers struct {
	Build  version.Info
	DBPing DBPing
}

// Ping handles GET /ping.
func (h Handlers) Ping(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("pong"))
}

type healthzResponse struct {
	Status   string `json:"status"`
	Database string `json:"database,omitempty"`
}

// Healthz handles GET /healthz.
func (h Handlers) Healthz(w http.ResponseWriter, r *http.Request) {
	body := healthzResponse{Status: "ok"}

	if h.DBPing != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := h.DBPing(ctx); err != nil {
			body.Status = "error"
			body.Database = "unavailable"
			response.JSON(w, http.StatusServiceUnavailable, body)
			return
		}
		body.Database = "ok"
	}

	response.JSON(w, http.StatusOK, body)
}

// Version handles GET /version.
func (h Handlers) Version(w http.ResponseWriter, _ *http.Request) {
	response.JSON(w, http.StatusOK, h.Build)
}
