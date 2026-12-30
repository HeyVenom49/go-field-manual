package failing

import "testing"

func TestTotal(t *testing.T) {
	tests := []struct {
		name  string
		items []int
		want  int
	}{
		{"empty", nil, 0},
		{"one item", []int{250}, 250},
		{"three items", []int{100, 200, 300}, 600},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Total(tt.items); got != tt.want {
				t.Errorf("Total(%v) = %d, want %d", tt.items, got, tt.want)
			}
		})
	}
}
