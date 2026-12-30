// Panicking is fine at startup for programmer errors (the Must pattern).
// os.Exit ends the program immediately: deferred calls do NOT run.
package main

import (
	"fmt"
	"os"
	"regexp"
)

// Must is a generic helper for values that can only fail because of a bug.
func Must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// Compiled once at startup. A typo in the pattern panics on boot, not mid-request.
var skuPattern = regexp.MustCompile(`^[A-Z]{3}-\d+$`)

func main() {
	defer fmt.Println("deferred: flush logs") // will NOT print

	fmt.Println(skuPattern.MatchString("MUG-1"), skuPattern.MatchString("mug1"))
	re := Must(regexp.Compile(`^\d{6}$`)) // Indian PIN code
	fmt.Println("411001 valid:", re.MatchString("411001"))

	fmt.Println("exiting with os.Exit(0)")
	os.Exit(0) // skips defers: flush or close things before calling it
}
