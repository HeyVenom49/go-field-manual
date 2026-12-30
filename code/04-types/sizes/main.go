// Go's basic types and their ranges.
package main

import (
	"fmt"
	"math"
	"unsafe"
)

func main() {
	var i int // 64 bits on 64-bit platforms (what servers run)
	fmt.Println("int bytes:    ", unsafe.Sizeof(i))
	fmt.Println("int8 range:   ", math.MinInt8, "to", math.MaxInt8)
	fmt.Println("uint8 range:   0 to", math.MaxUint8)
	fmt.Println("int32 max:    ", math.MaxInt32)
	fmt.Println("int64 max:    ", math.MaxInt64)
	fmt.Println("float64 max:  ", math.MaxFloat64)

	var b byte = 'A' // byte is an alias for uint8
	var r rune = '₹' // rune is an alias for int32: one Unicode code point
	fmt.Println("byte 'A' =", b, "| rune '₹' =", r, "| as string:", string(r))
	fmt.Printf("%T %T\n", b, r)
}
