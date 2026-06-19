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

func TestOpenAIProvider_Success(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		var body chatRequest
		err := json.NewDecoder(r.Body).Decode(&body)
		require.NoError(t, err)
		assert.Equal(t, "gpt-4o-mini", body.Model)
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

	provider := NewOpenAI("test-key", "gpt-4o-mini", mockServer.URL)
	p := provider.(*OpenAIProvider)
	p.client = &http.Client{Timeout: 5 * time.Second}
	p.baseURL = mockServer.URL

	result, err := p.Translate(context.Background(), "system", "user")
	assert.NoError(t, err)
	assert.Equal(t, `{"test":"translated"}`, result)
}

func TestOpenAIProvider_AuthError(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"Invalid API key"}`))
	}))
	defer mockServer.Close()

	provider := NewOpenAI("bad-key", "model", mockServer.URL)
	p := provider.(*OpenAIProvider)
	p.client = &http.Client{Timeout: 5 * time.Second}
	p.baseURL = mockServer.URL

	_, err := p.Translate(context.Background(), "system", "user")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "HTTP 401")
}

func TestOpenAIProvider_RateLimited(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"error":"Rate limited"}`))
	}))
	defer mockServer.Close()

	provider := NewOpenAI("key", "model", mockServer.URL)
	p := provider.(*OpenAIProvider)
	p.client = &http.Client{Timeout: 5 * time.Second}
	p.baseURL = mockServer.URL

	_, err := p.Translate(context.Background(), "system", "user")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "HTTP 429")
}

func TestOpenAIProvider_Timeout(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer mockServer.Close()

	provider := NewOpenAI("key", "model", mockServer.URL)
	p := provider.(*OpenAIProvider)
	p.client = &http.Client{Timeout: 5 * time.Millisecond}
	p.baseURL = mockServer.URL

	_, err := p.Translate(context.Background(), "system", "user")
	assert.Error(t, err)
}

func TestOpenAIProvider_EmptyChoices(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(chatResponse{Choices: []chatChoice{}})
	}))
	defer mockServer.Close()

	provider := NewOpenAI("key", "model", mockServer.URL)
	p := provider.(*OpenAIProvider)
	p.client = &http.Client{Timeout: 5 * time.Second}
	p.baseURL = mockServer.URL

	_, err := p.Translate(context.Background(), "system", "user")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "empty choices")
}

func TestOpenAIProvider_Name(t *testing.T) {
	provider := NewOpenAI("key", "model", "http://localhost")
	assert.Equal(t, "openai", provider.Name())
}

func TestOpenAIProvider_Model(t *testing.T) {
	provider := NewOpenAI("key", "custom-model", "http://localhost")
	assert.Equal(t, "custom-model", provider.Model())
}

func TestOpenAIProvider_EndpointFormat(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/chat/completions", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(chatResponse{
			Choices: []chatChoice{
				{Message: struct{ Content string `json:"content"` }{Content: `{}`}},
			},
		})
	}))
	defer mockServer.Close()

	provider := NewOpenAI("key", "model", mockServer.URL)
	p := provider.(*OpenAIProvider)
	p.client = &http.Client{Timeout: 5 * time.Second}
	p.baseURL = mockServer.URL

	_, err := p.Translate(context.Background(), "system", "user")
	assert.NoError(t, err)
}

func TestOpenAIProvider_ModelDefault(t *testing.T) {
	provider := NewOpenAI("key", "gpt-4o-mini", "http://localhost")
	assert.Equal(t, "gpt-4o-mini", provider.Model())
}

func TestOpenAIProvider_BaseURLConfig(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/chat/completions", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(chatResponse{
			Choices: []chatChoice{
				{Message: struct{ Content string `json:"content"` }{Content: `{}`}},
			},
		})
	}))
	defer mockServer.Close()

	provider := NewOpenAI("key", "model", mockServer.URL+"/custom")
	p := provider.(*OpenAIProvider)
	p.client = &http.Client{Timeout: 5 * time.Second}
	p.baseURL = mockServer.URL + "/custom"

	_, err := p.Translate(context.Background(), "system", "user")
	assert.NoError(t, err)
}
