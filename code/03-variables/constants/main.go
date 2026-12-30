// Constants, iota enums and untyped constants.
package main

import (
	"fmt"
	"time"
)

// OrderStatus is an enum built from iota, which counts 0, 1, 2... inside a const block.
type OrderStatus int

const (
	Pending   OrderStatus = iota // 0
	Paid                         // 1 (the expression repeats: OrderStatus = iota)
	Shipped                      // 2
	Delivered                    // 3
	Cancelled                    // 4
)

var statusNames = [...]string{"pending", "paid", "shipped", "delivered", "cancelled"}

// Byte sizes using iota in an expression; _ skips the first value.
const (
	_  = iota
	KB = 1 << (10 * iota) // 1 << 10
	MB                    // 1 << 20
	GB                    // 1 << 30
)

// Untyped constants have arbitrary precision until they are used.
const huge = 1 << 100
const maxUpload = 25 * MB

const requestTimeout = 3 * time.Second // typed: time.Duration

func main() {
	s := Shipped
	fmt.Println("status:", s, statusNames[s])
	fmt.Println("KB, MB, GB:", KB, MB, GB)
	fmt.Println("maxUpload bytes:", maxUpload)
	fmt.Println("huge >> 98 =", huge>>98) // fine: computed at compile time
	fmt.Println("timeout:", requestTimeout, "| in ms:", requestTimeout.Milliseconds())

	var ratio float64 = 1 / 3.0 // untyped constant becomes float64 here
	fmt.Printf("ratio: %.4f\n", ratio)
}
