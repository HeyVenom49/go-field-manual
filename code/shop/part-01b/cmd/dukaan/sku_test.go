package main

import (
	"strings"
	"testing"
)

func TestNormalizeSKU(t *testing.T) {
	got, err := normalizeSKU(" tea-01 ")
	if err != nil || got != "TEA-01" {
		t.Fatalf(`normalizeSKU(" tea-01 ") = %q, %v; want "TEA-01", nil`, got, err)
	}
	for _, bad := range []string{"té-1", "ab", strings.Repeat("A", 33), "A B", ""} {
		if got, err := normalizeSKU(bad); err == nil {
			t.Errorf("normalizeSKU(%q) = %q, want an error", bad, got)
		}
	}
}
