// iter.Pull turns a push iterator into next()/stop() calls, which you need
// to walk two sequences side by side, e.g. merging two sorted streams.
package main

import (
	"fmt"
	"iter"
	"slices"
)

func merge(a, b iter.Seq[int]) []int {
	nextA, stopA := iter.Pull(a)
	defer stopA() // always call stop, or the paused iterator is never cleaned up
	nextB, stopB := iter.Pull(b)
	defer stopB()

	var out []int
	va, okA := nextA()
	vb, okB := nextB()
	for okA || okB {
		if okA && (!okB || va <= vb) {
			out = append(out, va)
			va, okA = nextA()
		} else {
			out = append(out, vb)
			vb, okB = nextB()
		}
	}
	return out
}

func main() {
	dbIDs := slices.Values([]int{1, 4, 9, 12})
	cacheIDs := slices.Values([]int{2, 3, 10})
	fmt.Println(merge(dbIDs, cacheIDs))
}
