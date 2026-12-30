package shapes

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestAreas(t *testing.T) {
	if got := (Circle{R: 2}).Area(); !near(got, 4*math.Pi) {
		t.Errorf("Circle{R: 2}.Area() = %v, want %v", got, 4*math.Pi)
	}
	if got := (Square{Side: 3}).Area(); !near(got, 9) {
		t.Errorf("Square{Side: 3}.Area() = %v, want 9", got)
	}
}

func TestTotalArea(t *testing.T) {
	shapes := []Shape{Circle{R: 1}, Square{Side: 2}, Square{Side: 1}}
	if got, want := TotalArea(shapes), math.Pi+5; !near(got, want) {
		t.Fatalf("TotalArea = %v, want %v", got, want)
	}
	if got := TotalArea(nil); got != 0 {
		t.Fatalf("TotalArea(nil) = %v, want 0", got)
	}
}
