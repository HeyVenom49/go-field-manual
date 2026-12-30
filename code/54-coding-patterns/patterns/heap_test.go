package patterns

import (
	"slices"
	"strings"
	"testing"
)

func TestTopKFrequent(t *testing.T) {
	tests := []struct {
		words string
		k     int
		want  []string
	}{
		{"go is fun go is fast go", 2, []string{"go", "is"}},
		{"b a c b a b", 3, []string{"b", "a", "c"}},
		{"x y z", 2, []string{"x", "y"}}, // ties broken alphabetically
		{"one", 5, []string{"one"}},
		{"", 1, nil},
	}
	for _, tt := range tests {
		if got := TopKFrequent(strings.Fields(tt.words), tt.k); !slices.Equal(got, tt.want) {
			t.Errorf("TopKFrequent(%q, %d) = %v, want %v", tt.words, tt.k, got, tt.want)
		}
	}
}
