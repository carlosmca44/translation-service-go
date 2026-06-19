// Package config manages application configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all application configuration.
type Config struct {
	Port        int
	Host        string
	Provider    string
	Model       string
	APIKey      string
	BaseURL     string
	Timeout     time.Duration
	LogLevel    string
	LogFormat   string
	RateLimitRPS int
	HealthUser  string
	HealthPass  string
}

// supportedProviders maps valid provider names.
var supportedProviders = map[string]bool{
	"openrouter": true,
	"openai":     true,
	"anthropic":  true,
}

// defaultBaseURLs maps provider to default base URL.
var defaultBaseURLs = map[string]string{
	"openrouter": "https://openrouter.ai/api",
	"openai":     "https://api.openai.com/v1",
	"anthropic":  "https://api.anthropic.com/v1",
}

// defaultModels maps provider to default model.
var defaultModels = map[string]string{
	"openrouter": "tencent/hy3-preview:free",
	"openai":     "gpt-4o-mini",
	"anthropic":  "claude-3-haiku-20240307",
}

// LoadConfig reads configuration from environment variables.
func LoadConfig() *Config {
	cfg := &Config{
		Port:        getEnvInt("PORT", 5678),
		Host:        getEnv("HOST", "0.0.0.0"),
		Provider:    getEnv("PROVIDER", "openrouter"),
		Model:       getEnv("MODEL", ""),
		APIKey:      getEnv("API_KEY", ""),
		BaseURL:     getEnv("BASE_URL", ""),
		Timeout:     getEnvDuration("TIMEOUT", 60*time.Second),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
		LogFormat:   getEnv("LOG_FORMAT", "json"),
		RateLimitRPS: getEnvInt("RATE_LIMIT_RPS", 0),
		HealthUser:  getEnv("HEALTH_USER", ""),
		HealthPass:  getEnv("HEALTH_PASSWORD", ""),
	}

	// Set defaults based on provider if not explicitly set
	if cfg.Model == "" {
		if m, ok := defaultModels[cfg.Provider]; ok {
			cfg.Model = m
		} else {
			cfg.Model = "tencent/hy3-preview:free"
		}
	}
	if cfg.BaseURL == "" {
		if u, ok := defaultBaseURLs[cfg.Provider]; ok {
			cfg.BaseURL = u
		} else {
			cfg.BaseURL = "https://openrouter.ai/api"
		}
	}

	return cfg
}

// Validate checks configuration and returns an error if invalid.
func (c *Config) Validate() error {
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("invalid PORT: %d (must be 1-65535)", c.Port)
	}
	if c.APIKey == "" {
		return fmt.Errorf("API_KEY is required")
	}
	if !supportedProviders[c.Provider] {
		return fmt.Errorf("unsupported provider: %s (supported: openrouter, openai, anthropic)", c.Provider)
	}
	validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLevels[c.LogLevel] {
		return fmt.Errorf("invalid LOG_LEVEL: %s (supported: debug, info, warn, error)", c.LogLevel)
	}
	validFormats := map[string]bool{"json": true, "text": true}
	if !validFormats[c.LogFormat] {
		return fmt.Errorf("invalid LOG_FORMAT: %s (supported: json, text)", c.LogFormat)
	}
	return nil
}

// String returns a sanitized representation of the config (hides API key).
func (c *Config) String() string {
	keyDisplay := "sk-***"
	if c.APIKey == "" {
		keyDisplay = ""
	} else if len(c.APIKey) > 8 {
		keyDisplay = c.APIKey[:4] + "..." + c.APIKey[len(c.APIKey)-4:]
	}
	return fmt.Sprintf(
		"Config{Port=%d, Host=%s, Provider=%s, Model=%s, APIKey=%s, BaseURL=%s, Timeout=%s, LogLevel=%s, LogFormat=%s, RateLimitRPS=%d}",
		c.Port, c.Host, c.Provider, c.Model, keyDisplay, c.BaseURL, c.Timeout, c.LogLevel, c.LogFormat, c.RateLimitRPS,
	)
}

// getEnv reads an environment variable with a default value.
func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

// getEnvInt reads an integer environment variable.
func getEnvInt(key string, defaultVal int) int {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal
	}
	return n
}

// getEnvDuration reads a duration environment variable.
func getEnvDuration(key string, defaultVal time.Duration) time.Duration {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	d, err := time.ParseDuration(val)
	if err != nil {
		return defaultVal
	}
	return d
}

// SupportedProviders returns the list of supported provider names.
func SupportedProviders() []string {
	providers := make([]string, 0, len(supportedProviders))
	for p := range supportedProviders {
		providers = append(providers, p)
	}
	return providers
}

// NormalizeProvider normalizes provider name (lowercase trim).
func NormalizeProvider(provider string) string {
	return strings.ToLower(strings.TrimSpace(provider))
}
