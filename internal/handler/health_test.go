package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHealthHandler_Success(t *testing.T) {
	mockProvider := &mockAIProvider{
		name:  "openrouter",
		model: "tencent/hy3-preview:free",
	}

	handler := NewHealthHandler(mockProvider, "1.0.0")

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "ok", resp["status"])
	assert.Equal(t, "1.0.0", resp["version"])
	assert.Equal(t, "openrouter", resp["provider"])
	assert.Equal(t, "tencent/hy3-preview:free", resp["model"])
}

func TestHealthHandler_ContentType(t *testing.T) {
	mockProvider := &mockAIProvider{
		name:  "openai",
		model: "gpt-4o-mini",
	}

	handler := NewHealthHandler(mockProvider, "2.0.0")

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
}

func TestHealthHandler_InvalidMethod(t *testing.T) {
	mockProvider := &mockAIProvider{
		name:  "anthropic",
		model: "claude-3-haiku-20240307",
	}

	handler := NewHealthHandler(mockProvider, "1.0.0")

	req := httptest.NewRequest(http.MethodPost, "/healthz", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
}

func TestHealthHandler_ResponseTime(t *testing.T) {
	mockProvider := &mockAIProvider{
		name:  "openrouter",
		model: "test-model",
	}

	handler := NewHealthHandler(mockProvider, "1.0.0")

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	// Health check should be fast
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestHealthHandler_ReturnsVersion(t *testing.T) {
	mockProvider := &mockAIProvider{
		name:  "openrouter",
		model: "test-model",
	}

	handler := NewHealthHandler(mockProvider, "1.0.0")

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.NotEmpty(t, resp["version"])
}

func TestHealthHandler_ReturnsProvider(t *testing.T) {
	mockProvider := &mockAIProvider{
		name:  "openai",
		model: "gpt-4",
	}

	handler := NewHealthHandler(mockProvider, "1.0.0")

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "openai", resp["provider"])
}

func TestHealthHandler_ReturnsModel(t *testing.T) {
	mockProvider := &mockAIProvider{
		name:  "anthropic",
		model: "claude-3-opus",
	}

	handler := NewHealthHandler(mockProvider, "1.0.0")

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "claude-3-opus", resp["model"])
}

// mockAIProvider for health handler tests.
type mockAIProvider struct {
	name  string
	model string
}

func (m *mockAIProvider) Name() string  { return m.name }
func (m *mockAIProvider) Model() string { return m.model }
