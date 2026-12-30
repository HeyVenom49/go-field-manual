// A goroutine spinning in a tight loop with no function calls can't hog the
// only P forever: since Go 1.14 the runtime preempts it asynchronously.
package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	runtime.GOMAXPROCS(1) // one P: only one goroutine runs at a time

	go func() {
		for { // busy loop: never blocks, never calls a function
		}
	}()

	time.Sleep(20 * time.Millisecond) // main gives up the P to the spinner...
	fmt.Println("main got the CPU back: the spinning goroutine was preempted")
}
