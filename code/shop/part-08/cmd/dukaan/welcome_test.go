package main

import (
	"strings"
	"testing"
)

func TestWelcome(t *testing.T) {
	got := welcome()
	for _, want := range []string{"dukaan 0.1.0", "open for orders"} {
		if !strings.Contains(got, want) {
			t.Errorf("welcome() = %q, want it to contain %q", got, want)
		}
	}
}
