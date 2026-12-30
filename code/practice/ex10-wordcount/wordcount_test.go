package wordcount

import (
	"maps"
	"testing"
)

func TestWordCount(t *testing.T) {
	cases := []struct {
		in   string
		want map[string]int
	}{
		{"Go is fun. GO, go!", map[string]int{"go": 3, "is": 1, "fun": 1}},
		{"  one\ttwo\nthree  ", map[string]int{"one": 1, "two": 1, "three": 1}},
		{"Café café CAFÉ", map[string]int{"café": 3}},
		{"don't", map[string]int{"don": 1, "t": 1}},
		{"123 !!", map[string]int{}},
		{"", map[string]int{}},
	}
	for _, tc := range cases {
		got := WordCount(tc.in)
		if got == nil || !maps.Equal(got, tc.want) {
			t.Errorf("WordCount(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
