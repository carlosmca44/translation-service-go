package ai

// init registers all known providers.
func init() {
	Register("openrouter", func(apiKey, model, baseURL string) Provider {
		return NewOpenRouter(apiKey, model, baseURL)
	})
	Register("openai", func(apiKey, model, baseURL string) Provider {
		return NewOpenAI(apiKey, model, baseURL)
	})
	Register("anthropic", func(apiKey, model, baseURL string) Provider {
		return NewAnthropic(apiKey, model, baseURL)
	})
}
