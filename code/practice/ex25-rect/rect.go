// Package rect is exercise 25.
package rect

// Rect is a rectangle with width W and height H.
type Rect struct{ W, H float64 }

// Area returns W × H.
func (r Rect) Area() float64 { panic("TODO") }

// Perimeter returns the length around the rectangle.
func (r Rect) Perimeter() float64 { panic("TODO") }

// Scale multiplies both sides by f, changing r itself.
func (r *Rect) Scale(f float64) {
	panic("TODO: why does this method have a pointer receiver?")
}
