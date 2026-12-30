// Package rect is exercise 25.
package rect

// Rect is a rectangle with width W and height H.
type Rect struct{ W, H float64 }

// Area returns W × H.
func (r Rect) Area() float64 { return r.W * r.H }

// Perimeter returns the length around the rectangle.
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }

// Scale multiplies both sides by f, changing r itself.
func (r *Rect) Scale(f float64) {
	r.W *= f // pointer receiver: changes the caller's Rect, not a copy
	r.H *= f
}
