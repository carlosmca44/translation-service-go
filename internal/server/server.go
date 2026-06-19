// Package server provides the HTTP server setup, routing, and lifecycle management.
package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/translation-service/internal/ai"
	"github.com/translation-service/internal/config"
	"github.com/translation-service/internal/handler"
	"github.com/translation-service/internal/translator"
)

// Server wraps the HTTP server with its dependencies.
type Server struct {
	httpServer *http.Server
	cfg        *config.Config
	provider   ai.Provider
	logger     *slog.Logger
}

// New creates a new Server with all dependencies wired.
func New(cfg *config.Config) (*Server, error) {
	// Set up logging
	var logger *slog.Logger
	level := parseLogLevel(cfg.LogLevel)
	if cfg.LogFormat == "text" {
		logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	} else {
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	}
	slog.SetDefault(logger)

	// Create AI provider
	provider, err := ai.NewProvider(cfg.Provider, cfg.APIKey, cfg.Model, cfg.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create provider: %w", err)
	}

	// Create translator service
	svc := translator.NewService(provider)

	// Create handlers
	translateHandler := handler.NewTranslateHandler(svc)
	healthHandler := handler.NewHealthHandler(provider, "1.0.0")

	// Create rate limiter
	rateLimiter := NewRateLimiter(cfg.RateLimitRPS)

	// Set up router
	mux := http.NewServeMux()
	mux.Handle("/webhook/translate", translateHandler)
	mux.Handle("/healthz", healthHandler)

	// Apply middleware chain
	var h http.Handler = mux
	h = rateLimitMiddleware(rateLimiter)(h)
	h = loggingMiddleware(h)
	h = requestIDMiddleware(h)
	h = recoveryMiddleware(h)

	// Create HTTP server
	httpServer := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Handler:      h,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 120 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{
		httpServer: httpServer,
		cfg:        cfg,
		provider:   provider,
		logger:     logger,
	}, nil
}

// Start starts the HTTP server and blocks until shutdown.
func (s *Server) Start() error {
	s.logger.Info("server starting",
		"host", s.cfg.Host,
		"port", s.cfg.Port,
		"provider", s.provider.Name(),
		"model", s.provider.Model(),
	)

	// Channel to capture server errors
	errCh := make(chan error, 1)
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		s.logger.Info("shutting down", "signal", sig.String())
	case err := <-errCh:
		return fmt.Errorf("server error: %w", err)
	}

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	s.logger.Info("shutting down server gracefully", "timeout", "30s")
	if err := s.httpServer.Shutdown(ctx); err != nil {
		s.logger.Error("forced shutdown", "error", err)
		return err
	}

	s.logger.Info("server stopped gracefully")
	return nil
}

// parseLogLevel parses a log level string into slog.Level.
func parseLogLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
