package sku

import (
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	got, err := Normalize(" tea-01 ")
	if err != nil || got != "TEA-01" {
		t.Fatalf(`Normalize(" tea-01 ") = %q, %v; want "TEA-01", nil`, got, err)
	}
	for _, bad := range []string{"té-1", "ab", strings.Repeat("A", 33), "A B", ""} {
		if got, err := Normalize(bad); err == nil {
			t.Errorf("Normalize(%q) = %q, want an error", bad, got)
		}
	}
}
