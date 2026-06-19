package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/translation-service/internal/translator"
)

// mockTranslatorService implements a mock translator for testing.
type mockTranslatorService struct {
	translateFn func(ctx context.Context, req *translator.Request) *translator.Response
}

func (m *mockTranslatorService) Translate(ctx context.Context, req *translator.Request) *translator.Response {
	return m.translateFn(ctx, req)
}

func successResponse() *translator.Response {
	return &translator.Response{
		Success:   true,
		ErrorCode: nil,
		Message:   "Success",
		Data: []translator.ResponseItem{
			{
				Language:   "en",
				OutputData: map[string]interface{}{"key": "translated"},
			},
		},
	}
}

func errorResponse(msg string) *translator.Response {
	return &translator.Response{
		Success:   false,
		ErrorCode: nil,
		Message:   msg,
		Data:      nil,
	}
}

func TestTranslateHandler_Success(t *testing.T) {
	svc := &mockTranslatorService{
		translateFn: func(ctx context.Context, req *translator.Request) *translator.Response {
			return successResponse()
		},
	}

	handler := &TranslateHandler{service: svc}

	body := `{"input_data":{"a":"hola"},"input_language":"es","target_languages":["en"]}`
	req := httptest.NewRequest(http.MethodPost, "/webhook/translate", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, true, resp["success"])
}

func TestTranslateHandler_InvalidMethod(t *testing.T) {
	svc := &mockTranslatorService{}
	handler := &TranslateHandler{service: svc}

	req := httptest.NewRequest(http.MethodGet, "/webhook/translate", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, false, resp["success"])
}

func TestTranslateHandler_EmptyBody(t *testing.T) {
	svc := &mockTranslatorService{
		translateFn: func(ctx context.Context, req *translator.Request) *translator.Response {
			return errorResponse("Invalid input: input_data is required")
		},
	}

	handler := &TranslateHandler{service: svc}

	req := httptest.NewRequest(http.MethodPost, "/webhook/translate", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, false, resp["success"])
}

func TestTranslateHandler_InvalidJSON(t *testing.T) {
	svc := &mockTranslatorService{}
	handler := &TranslateHandler{service: svc}

	req := httptest.NewRequest(http.MethodPost, "/webhook/translate", strings.NewReader(`{invalid json}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, false, resp["success"])
	assert.Equal(t, "Invalid JSON body", resp["message"])
}

func TestTranslateHandler_NoContentType(t *testing.T) {
	svc := &mockTranslatorService{}
	handler := &TranslateHandler{service: svc}

	req := httptest.NewRequest(http.MethodPost, "/webhook/translate", strings.NewReader(`{"a":1}`))
	// No Content-Type header
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, false, resp["success"])
	assert.Contains(t, resp["message"], "Content-Type")
}

func TestTranslateHandler_TranslatorError(t *testing.T) {
	svc := &mockTranslatorService{
		translateFn: func(ctx context.Context, req *translator.Request) *translator.Response {
			return errorResponse("AI provider error")
		},
	}

	handler := &TranslateHandler{service: svc}

	body := `{"input_data":{"a":"b"},"input_language":"es","target_languages":["en"]}`
	req := httptest.NewRequest(http.MethodPost, "/webhook/translate", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, false, resp["success"])
	assert.Equal(t, "AI provider error", resp["message"])
}

func TestTranslateHandler_ResponseContentType(t *testing.T) {
	svc := &mockTranslatorService{
		translateFn: func(ctx context.Context, req *translator.Request) *translator.Response {
			return successResponse()
		},
	}

	handler := &TranslateHandler{service: svc}

	body := `{"input_data":{"a":"b"},"input_language":"es","target_languages":["en"]}`
	req := httptest.NewRequest(http.MethodPost, "/webhook/translate", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
}
