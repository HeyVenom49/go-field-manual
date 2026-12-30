// Command shortener runs the link-shortener API.
//
//	API_KEY=change-me go run ./45-capstone/cmd/shortener
//
// Configuration comes from the environment (Topic 39). It uses the in-memory
// store; swap in ext/45-capstone/pgstore for Postgres.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"goguide/45-capstone/internal/httpapi"
	"goguide/45-capstone/internal/memstore"
	"goguide/45-capstone/link"
)

// version is stamped at build time: go build -ldflags "-X main.version=v1.4.0".
var version = "dev"

type config struct {
	Addr      string
	BaseURL   string
	APIKey    string
	RateLimit int
}

func loadConfig() (config, error) {
	c := config{
		Addr:      getenv("ADDR", "127.0.0.1:8080"),
		BaseURL:   getenv("BASE_URL", "http://localhost:8080"),
		APIKey:    os.Getenv("API_KEY"),
		RateLimit: 60,
	}
	if v := os.Getenv("RATE_LIMIT"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return c, fmt.Errorf("RATE_LIMIT: want a non-negative integer, got %q", v)
		}
		c.RateLimit = n
	}
	if c.APIKey == "" {
		return c, errors.New("API_KEY is required")
	}
	return c, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("exiting", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := loadConfig()
	if err != nil {
		return err // fail fast on bad config, before serving anything
	}

	svc := link.NewService(memstore.New(), nil, nil)
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpapi.New(svc, logger, httpapi.Config{BaseURL: cfg.BaseURL, APIKey: cfg.APIKey, RateLimit: cfg.RateLimit}),
		ReadHeaderTimeout: 5 * time.Second, // Topic 34: never run without timeouts
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		// Logging the runtime setup makes container limits visible (Topic 46).
		logger.Info("listening", "addr", cfg.Addr, "version", version, "gomaxprocs", runtime.GOMAXPROCS(0))
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err // e.g. the port is in use
	case <-ctx.Done():
	}

	// Graceful shutdown (Topic 39): stop accepting, let in-flight requests finish.
	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	logger.Info("stopped cleanly")
	return nil
}
