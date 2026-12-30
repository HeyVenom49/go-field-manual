// A type satisfies an interface just by having its methods. No "implements" keyword.
package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
}

type Rect struct{ W, H float64 }
type Circle struct{ R float64 }

func (r Rect) Area() float64   { return r.W * r.H }
func (c Circle) Area() float64 { return math.Pi * c.R * c.R }

// fmt.Stringer is a standard one-method interface: String() string
func (r Rect) String() string { return fmt.Sprintf("Rect %gx%g", r.W, r.H) }

func total(shapes []Shape) float64 {
	sum := 0.0
	for _, s := range shapes { // dynamic dispatch: each calls its own Area
		sum += s.Area()
	}
	return sum
}

// Compile-time proof that the types satisfy Shape (costs nothing at run time)
var (
	_ Shape = Rect{}
	_ Shape = Circle{}
)

func main() {
	shapes := []Shape{Rect{3, 4}, Circle{1}}
	fmt.Printf("total area: %.2f\n", total(shapes))
	fmt.Println(shapes[0]) // fmt sees the Stringer and calls String()
	fmt.Println(shapes[1]) // Circle has no String(): default formatting

	var anything any = 42 // any = interface{}: every type satisfies it
	fmt.Printf("%v %T\n", anything, anything)
}
