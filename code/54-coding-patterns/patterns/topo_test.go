package patterns

import (
	"slices"
	"testing"
)

func TestCourseOrder(t *testing.T) {
	tests := []struct {
		name   string
		n      int
		prereq [][2]int // {course, mustTakeFirst}
		want   []int
	}{
		{"chain", 3, [][2]int{{1, 0}, {2, 1}}, []int{0, 1, 2}},
		{"diamond", 4, [][2]int{{1, 0}, {2, 0}, {3, 1}, {3, 2}}, []int{0, 1, 2, 3}},
		{"independent", 3, nil, []int{0, 1, 2}},
		{"cycle", 2, [][2]int{{0, 1}, {1, 0}}, nil},
	}
	for _, tt := range tests {
		if got := CourseOrder(tt.n, tt.prereq); !slices.Equal(got, tt.want) {
			t.Errorf("%s: CourseOrder = %v, want %v", tt.name, got, tt.want)
		}
	}
}
