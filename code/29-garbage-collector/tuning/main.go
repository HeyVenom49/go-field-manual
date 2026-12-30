// The two GC knobs: GOGC (how much the heap may grow between cycles) and
// GOMEMLIMIT (a soft cap on total memory). Both can be set from code too.
package main

import (
	"fmt"
	"math"
	"runtime/debug"
)

func main() {
	// SetGCPercent returns the previous value. Default is 100 (unless GOGC is set):
	// the next GC starts when the heap has grown 100% over the live heap.
	prev := debug.SetGCPercent(200)
	fmt.Println("default GOGC:", prev)
	debug.SetGCPercent(prev) // restore

	// SetMemoryLimit with a negative value only reads the current limit.
	limit := debug.SetMemoryLimit(-1)
	fmt.Println("no memory limit by default (math.MaxInt64):", limit == math.MaxInt64)

	// A container with 512 MiB: leave headroom for non-heap memory.
	debug.SetMemoryLimit(450 << 20)
	fmt.Println("new limit (MiB):", debug.SetMemoryLimit(-1)>>20)
}
