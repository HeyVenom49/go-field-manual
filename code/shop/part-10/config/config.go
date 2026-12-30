// Package config reads the shop's settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/you/dukaan/internal/memlimit"
)

// Config is every setting, already checked. An empty DatabaseURL means
// "use the memory store"; an empty RedisURL means "no cache".
type Config struct {
	Addr            string        // DUKAAN_ADDR, default ":8080"
	DatabaseURL     string        // DUKAAN_DATABASE_URL
	RedisURL        string        // DUKAAN_REDIS_URL
	LogLevel        slog.Level    // DUKAAN_LOG_LEVEL: debug, info, warn or error
	ShutdownTimeout time.Duration // DUKAAN_SHUTDOWN_TIMEOUT, default "20s"
	MetricsAddr     string        // DUKAAN_METRICS_ADDR, default ":9090" (used from Topic 47)
	MemoryLimit     string        // DUKAAN_MEMORY_LIMIT, e.g. "256MiB"
	// DrainDelay is how long to keep serving after /readyz turns 503,
	// while load balancers stop sending traffic (Topic 52). Default 0.
	// Kubernetes' grace period must cover DrainDelay + ShutdownTimeout.
	DrainDelay time.Duration // DUKAAN_DRAIN_DELAY, e.g. "5s"
}

// Load reads the settings through getenv (os.Getenv in main, a map in
// tests) and reports every bad value at once, so one restart fixes them
// all. Starting with a bad setting is worse than not starting.
func Load(getenv func(string) string) (Config, error) {
	or := func(name, def string) string {
		if v := getenv(name); v != "" {
			return v
		}
		return def
	}
	c := Config{
		Addr:        or("DUKAAN_ADDR", ":8080"),
		DatabaseURL: getenv("DUKAAN_DATABASE_URL"),
		RedisURL:    getenv("DUKAAN_REDIS_URL"),
		MetricsAddr: or("DUKAAN_METRICS_ADDR", ":9090"),
		MemoryLimit: getenv("DUKAAN_MEMORY_LIMIT"),
	}
	var errs []error
	if err := c.LogLevel.UnmarshalText([]byte(or("DUKAAN_LOG_LEVEL", "info"))); err != nil {
		errs = append(errs, fmt.Errorf("DUKAAN_LOG_LEVEL: want debug, info, warn or error"))
	}
	d, err := time.ParseDuration(or("DUKAAN_SHUTDOWN_TIMEOUT", "20s"))
	if err != nil || d <= 0 {
		errs = append(errs, fmt.Errorf("DUKAAN_SHUTDOWN_TIMEOUT: want a positive duration like 20s"))
	}
	c.ShutdownTimeout = d
	if c.DrainDelay, err = time.ParseDuration(or("DUKAAN_DRAIN_DELAY", "0s")); err != nil || c.DrainDelay < 0 {
		errs = append(errs, fmt.Errorf("DUKAAN_DRAIN_DELAY: want a duration like 5s"))
	}
	if _, err := memlimit.Parse(c.MemoryLimit); err != nil {
		errs = append(errs, fmt.Errorf("DUKAAN_MEMORY_LIMIT: %w", err))
	}
	return c, errors.Join(errs...)
}
