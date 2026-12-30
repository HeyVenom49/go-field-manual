// The math package, and the floating-point and integer surprises that come with numbers.
package main

import (
	"fmt"
	"math"
	"math/big"
	"slices"
)

func main() {
	fmt.Println(math.Sqrt(2), math.Pow(2, 10), math.Abs(-3.5), math.Floor(-2.5), math.Ceil(-2.5))
	fmt.Println(math.Round(2.5), math.Round(-2.5), math.RoundToEven(2.5), math.Trunc(-2.7))
	fmt.Println(math.MaxInt64, math.MinInt64, math.MaxUint32, math.Pi)

	// Floats are binary approximations.
	x, y := 0.1, 0.2
	a := x + y // float64 arithmetic at run time
	fmt.Println(a, a == 0.3, math.Abs(a-0.3) < 1e-9)
	fmt.Printf("%.2f\n", a)                     // round for display, not for storage
	fmt.Println(0.1+0.2 == 0.3, "<- constants") // computed exactly at compile time

	// Money: count the smallest unit in an integer.
	priceCents := int64(1999)
	fmt.Printf("3 x ₹%d.%02d = ₹%d.%02d\n", priceCents/100, priceCents%100, 3*priceCents/100, 3*priceCents%100)

	// Infinity and NaN don't panic; NaN isn't even equal to itself.
	zero := 0.0
	inf, nan := 1/zero, zero/zero
	fmt.Println(inf, -inf, nan, nan == nan, math.IsNaN(nan), math.IsInf(inf, 1))
	vals := []float64{3, nan, 1, 2}
	slices.Sort(vals) // slices.Sort puts NaNs first
	fmt.Println(vals)

	// Integers wrap silently on overflow; integer division truncates toward zero.
	var i8 int8 = 127
	i8++
	fmt.Println(i8, -7/2, -7%2, 7/2.0)

	// Arbitrary precision when int64 isn't enough.
	f := new(big.Int).MulRange(1, 30) // 30!
	fmt.Println("30! =", f, "| fits in int64:", f.IsInt64())
}
