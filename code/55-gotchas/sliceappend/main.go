// Slices share backing arrays. append writes into spare capacity when it
// can, so two slices from the same array can overwrite each other.
package main

import (
	"fmt"
	"slices"
)

func main() {
	base := make([]int, 3, 10) // len 3, cap 10: room to grow in place
	copy(base, []int{1, 2, 3})

	a := append(base, 4) // writes into base's array at index 3
	b := append(base, 5) // ...and so does this: same index 3!
	fmt.Println("a:", a, "b:", b, "(a changed too: they share one array)")

	// Fix 1: limit capacity with a full slice expression, forcing a copy.
	c := append(base[:3:3], 4)
	d := append(base[:3:3], 5)
	fmt.Println("c:", c, "d:", d, "(independent)")

	// Fix 2: clone when you need an independent copy.
	e := append(slices.Clone(base), 6)
	fmt.Println("e:", e, "base:", base)

	// A function that appends must return the slice: the caller's header
	// (len) doesn't change.
	grow := func(s []int) { s = append(s, 99) }
	s := []int{1}
	grow(s)
	fmt.Println("after grow(s):", s, "(append inside didn't reach the caller)")

	// Subslicing keeps the whole array alive.
	big := make([]byte, 10<<20)
	small := big[:16]           // pins 10 MB
	kept := slices.Clone(small) // 16 bytes, big can be collected
	fmt.Println("small cap:", cap(small), "cloned cap:", cap(kept))
}
