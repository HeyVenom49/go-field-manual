// Method sets: a value of type T has only the value-receiver methods; *T
// has both. So a T value can't satisfy an interface whose methods have
// pointer receivers. Also: integer overflow wraps silently.
package main

import (
	"fmt"
	"math"
)

type Counter struct{ n int }

func (c *Counter) Inc()      { c.n++ } // pointer receiver: modifies
func (c Counter) Value() int { return c.n }
func (c Counter) IncCopy()   { c.n++ } // value receiver: modifies a copy

type Incrementer interface{ Inc() }

func main() {
	var c Counter
	c.Inc() // fine: Go takes &c automatically for addressable values
	c.IncCopy()
	fmt.Println("after Inc and IncCopy:", c.Value())

	var i Incrementer = &c // *Counter has Inc
	// var j Incrementer = c // compile error: Counter does not implement
	//                       // Incrementer (method Inc has pointer receiver)
	i.Inc()
	fmt.Println("through the interface:", c.Value())

	// Map elements aren't addressable, so pointer methods can't be called:
	// m := map[string]Counter{}; m["a"].Inc() // compile error

	// Integer overflow wraps around silently, no panic.
	var x int8 = math.MaxInt8
	x++
	fmt.Println("int8 127 + 1 =", x)
	var u uint = 0
	u--
	fmt.Println("uint 0 - 1 =", u == math.MaxUint)

	// Integer division truncates toward zero; % keeps the dividend's sign.
	fmt.Println("-7/2 =", -7/2, " -7%2 =", -7%2, " 7.0/2 =", 7.0/2)
}
