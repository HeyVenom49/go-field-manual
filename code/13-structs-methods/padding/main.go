// Field order affects struct size: the compiler adds padding to align fields.
package main

import (
	"fmt"
	"unsafe"
)

type Loose struct {
	Active bool  // 1 byte + 7 bytes padding
	ID     int64 // 8 bytes
	Admin  bool  // 1 byte + 7 bytes padding
}

type Tight struct {
	ID     int64 // 8 bytes
	Active bool  // 1 byte
	Admin  bool  // 1 byte + 6 bytes padding
}

func main() {
	fmt.Println("Loose:", unsafe.Sizeof(Loose{}), "bytes")
	fmt.Println("Tight:", unsafe.Sizeof(Tight{}), "bytes")
	fmt.Println("for 1,000,000 records:",
		unsafe.Sizeof(Loose{})*1_000_000/1024, "KiB vs",
		unsafe.Sizeof(Tight{})*1_000_000/1024, "KiB")
}
