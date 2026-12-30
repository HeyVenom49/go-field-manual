package rect

import "testing"

func TestRect(t *testing.T) {
	r := Rect{W: 3, H: 4}
	if r.Area() != 12 || r.Perimeter() != 14 {
		t.Fatalf("Rect{3,4}: area %v perimeter %v, want 12 and 14", r.Area(), r.Perimeter())
	}
}

func TestRectScale(t *testing.T) {
	r := Rect{W: 3, H: 4}
	r.Scale(2) // needs a pointer receiver to change r
	if r.W != 6 || r.H != 8 {
		t.Fatalf("after Scale(2): %+v, want {W:6 H:8}", r)
	}
	if r.Area() != 48 {
		t.Fatalf("area after Scale(2) = %v, want 48", r.Area())
	}
}
