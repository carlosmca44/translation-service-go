package ai

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRegistry_OpenRouter(t *testing.T) {
	provider, err := NewProvider("openrouter", "key", "model", "http://localhost")
	assert.NoError(t, err)
	assert.NotNil(t, provider)
	assert.Equal(t, "openrouter", provider.Name())
	_, ok := provider.(*OpenRouterProvider)
	assert.True(t, ok)
}

func TestRegistry_OpenAI(t *testing.T) {
	provider, err := NewProvider("openai", "key", "model", "http://localhost")
	assert.NoError(t, err)
	assert.NotNil(t, provider)
	assert.Equal(t, "openai", provider.Name())
	_, ok := provider.(*OpenAIProvider)
	assert.True(t, ok)
}

func TestRegistry_Anthropic(t *testing.T) {
	provider, err := NewProvider("anthropic", "key", "model", "http://localhost")
	assert.NoError(t, err)
	assert.NotNil(t, provider)
	assert.Equal(t, "anthropic", provider.Name())
	_, ok := provider.(*AnthropicProvider)
	assert.True(t, ok)
}

func TestRegistry_Unknown(t *testing.T) {
	provider, err := NewProvider("unknown", "key", "model", "http://localhost")
	assert.Error(t, err)
	assert.Nil(t, provider)
	assert.Contains(t, err.Error(), "unsupported provider")
}

func TestRegistry_RegisteredProviders(t *testing.T) {
	providers := RegisteredProviders()
	assert.Contains(t, providers, "openrouter")
	assert.Contains(t, providers, "openai")
	assert.Contains(t, providers, "anthropic")
	assert.Len(t, providers, 3)
}

func TestRegistry_ProviderImplementsInterface(t *testing.T) {
	// Compile-time interface checks
	var _ Provider = (*OpenRouterProvider)(nil)
	var _ Provider = (*OpenAIProvider)(nil)
	var _ Provider = (*AnthropicProvider)(nil)
}

func TestRegistry_RegisterDuplicate(t *testing.T) {
	// Should not panic when registering the same provider twice
	assert.NotPanics(t, func() {
		Register("openrouter", func(apiKey, model, baseURL string) Provider {
			return NewOpenRouter(apiKey, model, baseURL)
		})
	})
}

func TestRegistry_CaseSensitivity(t *testing.T) {
	_, err := NewProvider("OpenRouter", "key", "model", "http://localhost")
	assert.Error(t, err, "provider registration should be case-sensitive")

	_, err = NewProvider("OPENAI", "key", "model", "http://localhost")
	assert.Error(t, err, "provider registration should be case-sensitive")
}
