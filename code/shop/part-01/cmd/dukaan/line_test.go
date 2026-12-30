package main

import (
	"strings"
	"testing"
)

func TestLineTotal(t *testing.T) {
	got, err := lineTotal(1250, 3)
	if err != nil || got != 3750 {
		t.Fatalf("lineTotal(1250, 3) = %d, %v; want 3750, nil", got, err)
	}
	for _, qty := range []int{0, -1} {
		if _, err := lineTotal(1250, qty); err == nil {
			t.Errorf("lineTotal(1250, %d): want an error", qty)
		}
	}
	_, err = lineTotal(1250, 1000)
	if err == nil || !strings.Contains(err.Error(), "qty over 999") {
		t.Errorf("lineTotal(1250, 1000) error = %v, want one containing %q", err, "qty over 999")
	}
}
