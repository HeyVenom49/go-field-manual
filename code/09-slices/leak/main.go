// A small sub-slice keeps its whole backing array alive.
package main

import (
	"fmt"
	"slices"
)

func loadLog() []byte { return make([]byte, 10<<20) } // a 10 MB file read into memory

func header(b []byte) []byte { return b[:16] } // shares the 10 MB array

func headerCopy(b []byte) []byte { return slices.Clone(b[:16]) } // copies just 16 bytes

func main() {
	h1 := header(loadLog())
	h2 := headerCopy(loadLog())
	fmt.Printf("h1 len=%d cap=%d (pins %d MB)\n", len(h1), cap(h1), cap(h1)>>20)
	fmt.Printf("h2 len=%d cap=%d (the 10 MB can be freed)\n", len(h2), cap(h2))
}
