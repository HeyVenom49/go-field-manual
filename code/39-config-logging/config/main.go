// 12-factor config: read from the environment (flags can override), apply
// defaults, validate everything at startup, and never print secrets.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"time"
)

type Secret string

// LogValue makes slog print a placeholder; String covers fmt.
func (Secret) LogValue() slog.Value { return slog.StringValue("[REDACTED]") }
func (Secret) String() string       { return "[REDACTED]" }

type Config struct {
	Addr            string
	DatabaseURL     Secret
	LogLevel        slog.Level
	ShutdownTimeout time.Duration
	MaxBodyBytes    int64
}

func Load(args []string, getenv func(string) string) (Config, error) {
	env := func(key, def string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return def
	}
	var errs []error
	cfg := Config{Addr: env("ADDR", ":8080"), DatabaseURL: Secret(getenv("DATABASE_URL"))}

	if err := cfg.LogLevel.UnmarshalText([]byte(env("LOG_LEVEL", "info"))); err != nil {
		errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
	}
	d, err := time.ParseDuration(env("SHUTDOWN_TIMEOUT", "20s"))
	if err != nil || d <= 0 {
		errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT: want a positive duration like 20s"))
	}
	cfg.ShutdownTimeout = d
	n, err := strconv.ParseInt(env("MAX_BODY_BYTES", "1048576"), 10, 64)
	if err != nil || n <= 0 {
		errs = append(errs, fmt.Errorf("MAX_BODY_BYTES: want a positive integer"))
	}
	cfg.MaxBodyBytes = n
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL: required"))
	} else if u, err := url.Parse(string(cfg.DatabaseURL)); err != nil || u.Scheme != "postgres" {
		errs = append(errs, errors.New("DATABASE_URL: must be a postgres:// URL"))
	}

	// Flags win over env for local overrides: ./api -addr :9090
	fs := flag.NewFlagSet("api", flag.ContinueOnError)
	fs.StringVar(&cfg.Addr, "addr", cfg.Addr, "listen address")
	if err := fs.Parse(args); err != nil {
		errs = append(errs, err)
	}
	return cfg, errors.Join(errs...) // report every problem at once
}

func main() {
	good := map[string]string{"DATABASE_URL": "postgres://app:hunter2@db:5432/shop", "LOG_LEVEL": "debug"}
	cfg, err := Load([]string{"-addr", ":9090"}, func(k string) string { return good[k] })
	fmt.Printf("config: %+v\nerr: %v\n\n", cfg, err)

	bad := map[string]string{"LOG_LEVEL": "loud", "SHUTDOWN_TIMEOUT": "soon"}
	_, err = Load(nil, func(k string) string { return bad[k] })
	fmt.Printf("startup refused:\n%v\n", err)
	if err != nil {
		os.Exit(0) // a real service would exit 1 here: fail fast, before taking traffic
	}
}
