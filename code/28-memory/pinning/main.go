// A small sub-slice keeps its whole backing array alive. If you keep a tiny
// piece of a huge buffer, copy it out so the big array can be collected.
package main

import (
	"bytes"
	"fmt"
	"slices"
)

func main() {
	upload := bytes.Repeat([]byte("x"), 10<<20) // a 10 MB request body
	copy(upload, "INV-2026-0042|...")

	idView := upload[:13]               // shares the 10 MB array
	idCopy := slices.Clone(upload[:13]) // its own 13-byte array
	idStr := string(upload[:13])        // strings copy too

	fmt.Printf("view: %q cap=%d bytes (pins 10 MB)\n", idView, cap(idView))
	fmt.Printf("copy: %q cap=%d bytes\n", idCopy, cap(idCopy))
	fmt.Printf("string: %q (independent of upload)\n", idStr)
}
