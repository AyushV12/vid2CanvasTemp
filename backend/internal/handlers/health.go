package handlers

import (
	"net/http"

	"annotations/internal/api"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// GetHealth keeps the legacy body {"status":"ok"}.
func (h *HealthHandler) GetHealth(w http.ResponseWriter, r *http.Request) {
	api.WriteLegacyJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
