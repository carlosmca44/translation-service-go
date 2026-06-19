// Package ai defines the AI provider interface and implementations.
package ai

import "context"

// Provider defines the interface for AI language model providers.
type Provider interface {
	// Translate sends a prompt to the LLM and returns the response text.
	Translate(ctx context.Context, systemPrompt, userPrompt string) (string, error)
	// Name returns the provider name (e.g., "openrouter", "openai", "anthropic").
	Name() string
	// Model returns the active model name.
	Model() string
}

// ProviderFactory is a function that creates a new Provider from config values.
type ProviderFactory func(apiKey, model, baseURL string) Provider

// registry holds registered provider factories.
var registry = make(map[string]ProviderFactory)

// Register registers a provider factory under the given name.
func Register(name string, factory ProviderFactory) {
	registry[name] = factory
}

// NewProvider creates a provider by name using the registered factory.
// Returns an error if the provider is not registered.
func NewProvider(name, apiKey, model, baseURL string) (Provider, error) {
	factory, ok := registry[name]
	if !ok {
		return nil, &ErrUnsupportedProvider{Name: name}
	}
	return factory(apiKey, model, baseURL), nil
}

// RegisteredProviders returns the list of registered provider names.
func RegisteredProviders() []string {
	names := make([]string, 0, len(registry))
	for n := range registry {
		names = append(names, n)
	}
	return names
}

// ErrUnsupportedProvider is returned when a provider is not registered.
type ErrUnsupportedProvider struct {
	Name string
}

func (e *ErrUnsupportedProvider) Error() string {
	return "unsupported provider: " + e.Name
}
