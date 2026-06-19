package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenRouterProvider_Success(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		var body chatRequest
		err := json.NewDecoder(r.Body).Decode(&body)
		require.NoError(t, err)
		assert.Equal(t, "test-model", body.Model)
		assert.Len(t, body.Messages, 2)
		assert.Equal(t, "system", body.Messages[0].Role)
		assert.Equal(t, "user", body.Messages[1].Role)

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(chatResponse{
			Choices: []chatChoice{
				{Message: struct{ Content string `json:"content"` }{Content: `{"test":"translated"}`}},
			},
		})
	}))
	defer mockServer.Close()

	provider := NewOpenRouter("test-key", "test-model", mockServer.URL)
	// Override client to use mock server
	p := provider.(*OpenRouterProvider)
	p.client = &http.Client{Timeout: 5 * time.Second}
	p.baseURL = mockServer.URL

	result, err := p.Translate(context.Background(), "system prompt", "user prompt")
	assert.NoError(t, err)
	assert.Equal(t, `{"test":"translated"}`, result)
}

func TestOpenRouterProvider_AuthError(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"Invalid API key"}`))
	}))
	defer mockServer.Close()

	provider := NewOpenRouter("bad-key", "test-model", mockServer.URL)
	p := provider.(*OpenRouterProvider)
	p.client = &http.Client{Timeout: 5 * time.Second}
	p.baseURL = mockServer.URL

	_, err := p.Translate(context.Background(), "system", "user")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "HTTP 401")
}

func TestOpenRouterProvider_RateLimited(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"error":"Rate limited"}`))
	}))
	defer mockServer.Close()

	provider := NewOpenRouter("key", "model", mockServer.URL)
	p := provider.(*OpenRouterProvider)
	p.client = &http.Client{Timeout: 5 * time.Second}
	p.baseURL = mockServer.URL

	_, err := p.Translate(context.Background(), "system", "user")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "HTTP 429")
}

func TestOpenRouterProvider_Timeout(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer mockServer.Close()

	provider := NewOpenRouter("key", "model", mockServer.URL)
	p := provider.(*OpenRouterProvider)
	p.client = &http.Client{Timeout: 10 * time.Millisecond}
	p.baseURL = mockServer.URL

	ctx := context.Background()
	_, err := p.Translate(ctx, "system", "user")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "timeout") // Go's HTTP client timeout error
}

func TestOpenRouterProvider_EmptyChoices(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(chatResponse{Choices: []chatChoice{}})
	}))
	defer mockServer.Close()

	provider := NewOpenRouter("key", "model", mockServer.URL)
	p := provider.(*OpenRouterProvider)
	p.client = &http.Client{Timeout: 5 * time.Second}
	p.baseURL = mockServer.URL

	_, err := p.Translate(context.Background(), "system", "user")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "empty choices")
}

func TestOpenRouterProvider_Name(t *testing.T) {
	provider := NewOpenRouter("key", "model", "http://localhost")
	assert.Equal(t, "openrouter", provider.Name())
}

func TestOpenRouterProvider_Model(t *testing.T) {
	provider := NewOpenRouter("key", "test-model", "http://localhost")
	assert.Equal(t, "test-model", provider.Model())
}

func TestOpenRouterProvider_EndpointFormat(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/chat/completions", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(chatResponse{
			Choices: []chatChoice{
				{Message: struct{ Content string `json:"content"` }{Content: `{}`}},
			},
		})
	}))
	defer mockServer.Close()

	provider := NewOpenRouter("key", "model", mockServer.URL)
	p := provider.(*OpenRouterProvider)
	p.client = &http.Client{Timeout: 5 * time.Second}
	p.baseURL = mockServer.URL

	_, err := p.Translate(context.Background(), "system", "user")
	assert.NoError(t, err)
}
