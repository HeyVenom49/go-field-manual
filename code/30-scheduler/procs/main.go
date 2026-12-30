// GOMAXPROCS = number of Ps = how many goroutines can run Go code at the same
// instant. Since Go 1.25 the default also respects container CPU limits.
package main

import (
	"fmt"
	"runtime"
)

func main() {
	procs := runtime.GOMAXPROCS(0) // 0 = just read the current value
	fmt.Println("GOMAXPROCS is at least 1:", procs >= 1)
	fmt.Println("GOMAXPROCS <= NumCPU on this machine:", procs <= runtime.NumCPU())

	prev := runtime.GOMAXPROCS(2) // set it (rarely needed in real code)
	fmt.Println("now:", runtime.GOMAXPROCS(0), "| previous value returned:", prev == procs)
	runtime.GOMAXPROCS(prev)

	fmt.Println("goroutines right now:", runtime.NumGoroutine()) // just main
}
