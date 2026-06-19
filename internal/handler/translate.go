// Package handler implements HTTP handlers for the translation service.
package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/translation-service/internal/translator"
)

// TranslateHandler handles POST /webhook/translate requests.
type TranslateHandler struct {
	service *translator.Service
}

// NewTranslateHandler creates a new TranslateHandler.
func NewTranslateHandler(service *translator.Service) *TranslateHandler {
	return &TranslateHandler{service: service}
}

// ServeHTTP implements the http.Handler interface.
func (h *TranslateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "Method not allowed")
		return
	}

	// Check content type
	ct := r.Header.Get("Content-Type")
	if ct != "application/json" {
		writeError(w, "Content-Type must be application/json")
		return
	}

	// Decode request body
	var req translator.Request
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		writeError(w, "Invalid JSON body")
		return
	}

	slog.Debug("translate request received",
		"input_language", req.InputLanguage,
		"target_languages", req.TargetLanguages,
	)

	// Process translation
	resp := h.service.Translate(r.Context(), &req)

	// Write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("failed to encode response", "error", err)
	}
}

// writeError writes a standard error response.
func writeError(w http.ResponseWriter, message string) {
	resp := map[string]interface{}{
		"success":   false,
		"errorCode": nil,
		"message":   message,
		"data":      nil,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
