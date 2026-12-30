// Sub-slices share the backing array. append can overwrite data you still use.
package main

import (
	"fmt"
	"slices"
)

func main() {
	orders := []string{"A", "B", "C", "D", "E"}
	firstTwo := orders[0:2] // len 2, cap 5: shares orders' array

	firstTwo[0] = "a" // visible through orders too
	fmt.Println("orders:", orders)

	firstTwo = append(firstTwo, "X") // cap allows it, so it writes into orders[2]!
	fmt.Println("orders:", orders, "<- C was overwritten")

	// Fix 1: full slice expression limits capacity, forcing append to copy
	orders = []string{"A", "B", "C", "D", "E"}
	safe := orders[0:2:2] // len 2, cap 2
	safe = append(safe, "X")
	fmt.Println("orders:", orders, "safe:", safe)

	// Fix 2: copy into a new slice (or slices.Clone)
	dst := make([]string, 2)
	n := copy(dst, orders) // copies min(len(dst), len(src)) elements
	clone := slices.Clone(orders[:2])
	fmt.Println("copied", n, dst, clone)
}
