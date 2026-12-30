package config

import (
	"strings"
	"testing"
	"time"
)

func TestDrainDelay(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	c, err := Load(env(nil))
	if err != nil || c.DrainDelay != 0 {
		t.Errorf("default = %v, %v; want 0 (no delay outside Kubernetes)", c.DrainDelay, err)
	}
	c, err = Load(env(map[string]string{"DUKAAN_DRAIN_DELAY": "5s"}))
	if err != nil || c.DrainDelay != 5*time.Second {
		t.Errorf("5s = %v, %v", c.DrainDelay, err)
	}
	for _, bad := range []string{"-1s", "soon"} {
		if _, err := Load(env(map[string]string{"DUKAAN_DRAIN_DELAY": bad})); err == nil || !strings.Contains(err.Error(), "DUKAAN_DRAIN_DELAY") {
			t.Errorf("%q: err = %v, want one naming DUKAAN_DRAIN_DELAY", bad, err)
		}
	}
}
