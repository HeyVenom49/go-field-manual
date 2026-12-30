// Package shapes is exercise 27.
package shapes

import "math"

// Shape is anything with an area.
type Shape interface {
	Area() float64
}

// Circle has radius R.
type Circle struct{ R float64 }

// Square has side length Side.
type Square struct{ Side float64 }

// Area of a circle: π r².
func (c Circle) Area() float64 { return math.Pi * c.R * c.R }

// Area of a square: side².
func (s Square) Area() float64 { return s.Side * s.Side }

// TotalArea adds up the areas of all shapes. It works for any type with an
// Area method, including ones written later.
func TotalArea(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area() // dynamic dispatch through the interface
	}
	return total
}
