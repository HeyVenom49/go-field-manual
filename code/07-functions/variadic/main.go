// Variadic functions accept any number of trailing arguments as a slice.
package main

import (
	"fmt"
	"strings"
)

func sum(nums ...int) int { // nums is a []int inside the function
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// A logger that takes a message plus key/value pairs, like log/slog.
func logInfo(msg string, kv ...any) {
	var b strings.Builder
	b.WriteString("level=INFO msg=" + fmt.Sprintf("%q", msg))
	for i := 0; i+1 < len(kv); i += 2 {
		fmt.Fprintf(&b, " %v=%v", kv[i], kv[i+1])
	}
	fmt.Println(b.String())
}

func main() {
	fmt.Println(sum())        // zero arguments: nums is nil
	fmt.Println(sum(1, 2, 3)) // three arguments

	prices := []int{199, 299, 499}
	fmt.Println(sum(prices...)) // spread an existing slice with ...

	logInfo("order created", "order_id", 1042, "user", "asha", "total", 997)
}
