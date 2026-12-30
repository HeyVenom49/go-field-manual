package patterns

import "testing"

func TestLongestUniqueSubstring(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{"abcabcbb", 3},
		{"bbbbb", 1},
		{"pwwkew", 3},
		{"", 0},
		{"abba", 2},
		{"héllo wörld", 7}, // counts runes, not bytes: "o wörld"
	}
	for _, tt := range tests {
		if got := LongestUniqueSubstring(tt.s); got != tt.want {
			t.Errorf("LongestUniqueSubstring(%q) = %d, want %d", tt.s, got, tt.want)
		}
	}
}
