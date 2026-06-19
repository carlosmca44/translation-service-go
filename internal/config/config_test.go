package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_Defaults(t *testing.T) {
	// Clear env vars
	for _, key := range []string{"PORT", "HOST", "PROVIDER", "MODEL", "API_KEY", "BASE_URL", "TIMEOUT", "LOG_LEVEL", "LOG_FORMAT", "RATE_LIMIT_RPS"} {
		os.Unsetenv(key)
	}
	// Set required API_KEY
	os.Setenv("API_KEY", "test-key")
	defer os.Unsetenv("API_KEY")

	cfg := LoadConfig()
	assert.Equal(t, 5678, cfg.Port)
	assert.Equal(t, "0.0.0.0", cfg.Host)
	assert.Equal(t, "openrouter", cfg.Provider)
	assert.Equal(t, "tencent/hy3-preview:free", cfg.Model)
	assert.Equal(t, "test-key", cfg.APIKey)
	assert.Equal(t, "https://openrouter.ai/api", cfg.BaseURL)
	assert.Equal(t, 60*time.Second, cfg.Timeout)
	assert.Equal(t, "info", cfg.LogLevel)
	assert.Equal(t, "json", cfg.LogFormat)
	assert.Equal(t, 0, cfg.RateLimitRPS)
}

func TestConfig_CustomValues(t *testing.T) {
	os.Setenv("PORT", "8080")
	os.Setenv("HOST", "127.0.0.1")
	os.Setenv("PROVIDER", "openai")
	os.Setenv("MODEL", "gpt-4")
	os.Setenv("API_KEY", "sk-custom")
	os.Setenv("BASE_URL", "https://custom.api.com")
	os.Setenv("TIMEOUT", "30s")
	os.Setenv("LOG_LEVEL", "debug")
	os.Setenv("LOG_FORMAT", "text")
	os.Setenv("RATE_LIMIT_RPS", "10")
	defer os.Unsetenv("PORT")
	defer os.Unsetenv("HOST")
	defer os.Unsetenv("PROVIDER")
	defer os.Unsetenv("MODEL")
	defer os.Unsetenv("API_KEY")
	defer os.Unsetenv("BASE_URL")
	defer os.Unsetenv("TIMEOUT")
	defer os.Unsetenv("LOG_LEVEL")
	defer os.Unsetenv("LOG_FORMAT")
	defer os.Unsetenv("RATE_LIMIT_RPS")

	cfg := LoadConfig()
	assert.Equal(t, 8080, cfg.Port)
	assert.Equal(t, "127.0.0.1", cfg.Host)
	assert.Equal(t, "openai", cfg.Provider)
	assert.Equal(t, "gpt-4", cfg.Model)
	assert.Equal(t, "https://custom.api.com", cfg.BaseURL)
	assert.Equal(t, 30*time.Second, cfg.Timeout)
	assert.Equal(t, "debug", cfg.LogLevel)
	assert.Equal(t, "text", cfg.LogFormat)
	assert.Equal(t, 10, cfg.RateLimitRPS)
}

func TestConfig_APIKeyMissing(t *testing.T) {
	os.Unsetenv("API_KEY")
	cfg := LoadConfig()
	cfg.APIKey = ""
	err := cfg.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "API_KEY is required")
}

func TestConfig_InvalidProvider(t *testing.T) {
	os.Setenv("PROVIDER", "invalid")
	os.Setenv("API_KEY", "test")
	defer os.Unsetenv("PROVIDER")
	defer os.Unsetenv("API_KEY")

	cfg := LoadConfig()
	err := cfg.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported provider")
}

func TestConfig_InvalidTimeout(t *testing.T) {
	os.Setenv("TIMEOUT", "not-a-duration")
	os.Setenv("API_KEY", "test")
	defer os.Unsetenv("TIMEOUT")
	defer os.Unsetenv("API_KEY")

	cfg := LoadConfig()
	// Should default to 60s
	assert.Equal(t, 60*time.Second, cfg.Timeout)
}

func TestConfig_InvalidLogLevel(t *testing.T) {
	os.Setenv("LOG_LEVEL", "ultra_debug")
	os.Setenv("API_KEY", "test")
	defer os.Unsetenv("LOG_LEVEL")
	defer os.Unsetenv("API_KEY")

	cfg := LoadConfig()
	err := cfg.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid LOG_LEVEL")
}

func TestConfig_InvalidPort(t *testing.T) {
	os.Setenv("PORT", "99999")
	os.Setenv("API_KEY", "test")
	defer os.Unsetenv("PORT")
	defer os.Unsetenv("API_KEY")

	cfg := LoadConfig()
	err := cfg.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid PORT")
}

func TestConfig_ProviderDefaultModels(t *testing.T) {
	testCases := []struct {
		provider    string
		expectedModel string
	}{
		{"openrouter", "tencent/hy3-preview:free"},
		{"openai", "gpt-4o-mini"},
		{"anthropic", "claude-3-haiku-20240307"},
	}

	for _, tc := range testCases {
		t.Run(tc.provider, func(t *testing.T) {
			os.Setenv("PROVIDER", tc.provider)
			os.Setenv("API_KEY", "test")
			defer os.Unsetenv("PROVIDER")
			defer os.Unsetenv("API_KEY")

			cfg := LoadConfig()
			assert.Equal(t, tc.expectedModel, cfg.Model)
		})
	}
}

func TestConfig_StringHidesAPIKey(t *testing.T) {
	os.Setenv("API_KEY", "sk-secret-key-12345")
	defer os.Unsetenv("API_KEY")

	cfg := LoadConfig()
	str := cfg.String()
	assert.NotContains(t, str, "sk-secret-key-12345")
	assert.Contains(t, str, "sk-")
}

func TestConfig_Validate_ValidConfig(t *testing.T) {
	os.Setenv("API_KEY", "test-key")
	os.Setenv("PROVIDER", "openrouter")
	defer os.Unsetenv("API_KEY")
	defer os.Unsetenv("PROVIDER")

	cfg := LoadConfig()
	err := cfg.Validate()
	assert.NoError(t, err)
}

func TestSupportedProviders(t *testing.T) {
	providers := SupportedProviders()
	assert.Contains(t, providers, "openrouter")
	assert.Contains(t, providers, "openai")
	assert.Contains(t, providers, "anthropic")
	assert.Len(t, providers, 3)
}

func TestNormalizeProvider(t *testing.T) {
	assert.Equal(t, "openrouter", NormalizeProvider("OpenRouter"))
	assert.Equal(t, "openai", NormalizeProvider("  OPENAI  "))
	assert.Equal(t, "anthropic", NormalizeProvider("Anthropic"))
}

func TestConfig_LogFormatValidation(t *testing.T) {
	os.Setenv("API_KEY", "test")
	os.Setenv("LOG_FORMAT", "csv")
	defer os.Unsetenv("API_KEY")
	defer os.Unsetenv("LOG_FORMAT")

	cfg := LoadConfig()
	err := cfg.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid LOG_FORMAT")
}
