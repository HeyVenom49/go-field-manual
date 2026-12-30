package patterns

import "testing"

func TestShortestPathGrid(t *testing.T) {
	tests := []struct {
		name string
		grid []string
		want int
	}{
		{"open", []string{
			"S..",
			"...",
			"..E"}, 4},
		{"walls force a detour", []string{
			"S.#.",
			".##.",
			"...E"}, 5},
		{"blocked", []string{
			"S#E",
			"##.",
			"..."}, -1},
		{"start is end", []string{"X"}, 0},
	}
	for _, tt := range tests {
		if got := ShortestPathGrid(tt.grid); got != tt.want {
			t.Errorf("%s: ShortestPathGrid = %d, want %d", tt.name, got, tt.want)
		}
	}
}
