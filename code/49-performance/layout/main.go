// Field order changes struct size: the compiler pads fields to their
// alignment. Ordering fields from largest to smallest removes the padding,
// which matters when you hold millions of these in a slice or cache.
package main

import (
	"fmt"
	"unsafe"
)

// Padded wastes space: each small field before a big one gets padded.
type Padded struct {
	Active  bool    // 1 byte, then 7 bytes padding
	Clicks  int64   // 8
	Premium bool    // 1 byte, then 3 bytes padding
	Region  int32   // 4
	Deleted bool    // 1 byte, then 7 bytes padding
	Score   float64 // 8
}

// Packed holds the same fields, largest first.
type Packed struct {
	Clicks  int64
	Score   float64
	Region  int32
	Active  bool
	Premium bool
	Deleted bool
}

func main() {
	var p Padded
	var q Packed
	fmt.Printf("Padded: %2d bytes (offsets: Active %d, Clicks %d, Premium %d, Region %d, Deleted %d, Score %d)\n",
		unsafe.Sizeof(p), unsafe.Offsetof(p.Active), unsafe.Offsetof(p.Clicks), unsafe.Offsetof(p.Premium),
		unsafe.Offsetof(p.Region), unsafe.Offsetof(p.Deleted), unsafe.Offsetof(p.Score))
	fmt.Printf("Packed: %2d bytes (offsets: Clicks %d, Score %d, Region %d, Active %d, Premium %d, Deleted %d)\n",
		unsafe.Sizeof(q), unsafe.Offsetof(q.Clicks), unsafe.Offsetof(q.Score), unsafe.Offsetof(q.Region),
		unsafe.Offsetof(q.Active), unsafe.Offsetof(q.Premium), unsafe.Offsetof(q.Deleted))

	const n = 10_000_000
	saved := (unsafe.Sizeof(p) - unsafe.Sizeof(q)) * n
	fmt.Printf("for %d items in a slice: %d MB vs %d MB (%d MB saved)\n",
		n, unsafe.Sizeof(p)*n>>20, unsafe.Sizeof(q)*n>>20, saved>>20)

	// A slice header is 3 words; an interface is 2; a string is 2.
	fmt.Println("[]int:", unsafe.Sizeof([]int{}), "string:", unsafe.Sizeof(""), "any:", unsafe.Sizeof(any(nil)), "bytes (64-bit)")
}
