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

func TestAnthropicProvider_Success(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "test-key", r.Header.Get("x-api-key"))
		assert.Equal(t, "2023-06-01", r.Header.Get("anthropic-version"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		var body anthropicRequest
		err := json.NewDecoder(r.Body).Decode(&body)
		require.NoError(t, err)
		assert.Equal(t, "claude-3-haiku-20240307", body.Model)
		assert.Equal(t, 4096, body.MaxTokens)
		assert.Equal(t, "system prompt", body.System)
		assert.Len(t, body.Messages, 1)
		assert.Equal(t, "user", body.Messages[0].Role)

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(anthropicResponse{
			Content: []anthropicContentBlock{
				{Text: `{"test":"translated"}`},
			},
		})
	}))
	defer mockServer.Close()

	provider := NewAnthropic("test-key", "claude-3-haiku-20240307", mockServer.URL)
	p := provider.(*AnthropicProvider)
	p.client = &http.Client{Timeout: 5 * time.Second}
	p.baseURL = mockServer.URL

	result, err := p.Translate(context.Background(), "system prompt", "user prompt")
	assert.NoError(t, err)
	assert.Equal(t, `{"test":"translated"}`, result)
}

func TestAnthropicProvider_AuthError(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"Invalid API key"}`))
	}))
	defer mockServer.Close()

	provider := NewAnthropic("bad-key", "model", mockServer.URL)
	p := provider.(*AnthropicProvider)
	p.client = &http.Client{Timeout: 5 * time.Second}
	p.baseURL = mockServer.URL

	_, err := p.Translate(context.Background(), "system", "user")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "HTTP 401")
}

func TestAnthropicProvider_RateLimited(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"error":"Rate limited"}`))
	}))
	defer mockServer.Close()

	provider := NewAnthropic("key", "model", mockServer.URL)
	p := provider.(*AnthropicProvider)
	p.client = &http.Client{Timeout: 5 * time.Second}
	p.baseURL = mockServer.URL

	_, err := p.Translate(context.Background(), "system", "user")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "HTTP 429")
}

func TestAnthropicProvider_Timeout(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer mockServer.Close()

	provider := NewAnthropic("key", "model", mockServer.URL)
	p := provider.(*AnthropicProvider)
	p.client = &http.Client{Timeout: 5 * time.Millisecond}
	p.baseURL = mockServer.URL

	_, err := p.Translate(context.Background(), "system", "user")
	assert.Error(t, err)
}

func TestAnthropicProvider_EmptyContent(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(anthropicResponse{Content: []anthropicContentBlock{}})
	}))
	defer mockServer.Close()

	provider := NewAnthropic("key", "model", mockServer.URL)
	p := provider.(*AnthropicProvider)
	p.client = &http.Client{Timeout: 5 * time.Second}
	p.baseURL = mockServer.URL

	_, err := p.Translate(context.Background(), "system", "user")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "empty content")
}

func TestAnthropicProvider_Name(t *testing.T) {
	provider := NewAnthropic("key", "model", "http://localhost")
	assert.Equal(t, "anthropic", provider.Name())
}

func TestAnthropicProvider_Model(t *testing.T) {
	provider := NewAnthropic("key", "custom-model", "http://localhost")
	assert.Equal(t, "custom-model", provider.Model())
}

func TestAnthropicProvider_ModelDefault(t *testing.T) {
	provider := NewAnthropic("key", "claude-3-haiku-20240307", "http://localhost")
	assert.Equal(t, "claude-3-haiku-20240307", provider.Model())
}

func TestAnthropicProvider_EndpointFormat(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/messages", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(anthropicResponse{
			Content: []anthropicContentBlock{
				{Text: `{}`},
			},
		})
	}))
	defer mockServer.Close()

	provider := NewAnthropic("key", "model", mockServer.URL)
	p := provider.(*AnthropicProvider)
	p.client = &http.Client{Timeout: 5 * time.Second}
	p.baseURL = mockServer.URL

	_, err := p.Translate(context.Background(), "system", "user")
	assert.NoError(t, err)
}
