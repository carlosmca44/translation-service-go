package handler

import (
	"encoding/json"
	"net/http"

	"github.com/translation-service/internal/ai"
)

// HealthHandler handles GET /healthz requests.
type HealthHandler struct {
	provider ai.Provider
	version  string
}

// NewHealthHandler creates a new HealthHandler.
func NewHealthHandler(provider ai.Provider, version string) *HealthHandler {
	return &HealthHandler{provider: provider, version: version}
}

// ServeHTTP implements the http.Handler interface.
func (h *HealthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	resp := map[string]interface{}{
		"status":   "ok",
		"version":  h.version,
		"provider": h.provider.Name(),
		"model":    h.provider.Model(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
