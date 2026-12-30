package config

import (
	"log/slog"
	"strings"
	"testing"
	"time"
)

func env(kv ...string) func(string) string {
	m := map[string]string{}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i]] = kv[i+1]
	}
	return func(k string) string { return m[k] }
}

func TestDefaults(t *testing.T) {
	c, err := Load(env())
	if err != nil {
		t.Fatal(err)
	}
	want := Config{Addr: ":8080", LogLevel: slog.LevelInfo, ShutdownTimeout: 20 * time.Second, MetricsAddr: ":9090"}
	if c != want {
		t.Errorf("defaults = %+v, want %+v", c, want)
	}
}

func TestAllSet(t *testing.T) {
	c, err := Load(env("DUKAAN_ADDR", ":9000", "DUKAAN_DATABASE_URL", "postgres://x", "DUKAAN_REDIS_URL", "redis://y",
		"DUKAAN_LOG_LEVEL", "debug", "DUKAAN_SHUTDOWN_TIMEOUT", "5s", "DUKAAN_MEMORY_LIMIT", "256MiB"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Addr != ":9000" || c.DatabaseURL != "postgres://x" || c.RedisURL != "redis://y" || c.LogLevel != slog.LevelDebug || c.ShutdownTimeout != 5*time.Second || c.MemoryLimit != "256MiB" {
		t.Errorf("config = %+v", c)
	}
}

func TestBadValues(t *testing.T) {
	_, err := Load(env("DUKAAN_SHUTDOWN_TIMEOUT", "soon", "DUKAAN_LOG_LEVEL", "loud", "DUKAAN_MEMORY_LIMIT", "12XB"))
	if err == nil {
		t.Fatal("want an error")
	}
	// Every mistake is reported at once, each naming its variable.
	for _, name := range []string{"DUKAAN_SHUTDOWN_TIMEOUT", "DUKAAN_LOG_LEVEL", "DUKAAN_MEMORY_LIMIT"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error %q doesn't name %s", err, name)
		}
	}
	if _, err := Load(env("DUKAAN_SHUTDOWN_TIMEOUT", "-1s")); err == nil {
		t.Error("negative timeout: want an error")
	}
}
