// Integer overflow wraps around silently at run time.
package main

import (
	"fmt"
	"math"
)

func main() {
	var counter int8 = 127
	counter++ // no panic: wraps to the minimum
	fmt.Println("int8 127 + 1 =", counter)

	var stock uint = 0
	stock-- // unsigned wraps to the maximum
	fmt.Println("uint 0 - 1   =", stock)

	big := int64(math.MaxInt32) + 1
	fmt.Println("int64 -> int32 conversion:", int32(big)) // truncates high bits

	// Detect overflow before it happens
	a, b := int64(math.MaxInt64), int64(1)
	if a > math.MaxInt64-b {
		fmt.Println("would overflow: refusing to add")
	}

	// var x int8 = 200 // compile error: constant 200 overflows int8
}
