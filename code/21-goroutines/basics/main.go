// The go keyword starts a function in a new goroutine. main does not wait for
// goroutines: when main returns, the program ends and they are killed.
package main

import (
	"fmt"
	"sync"
)

func main() {
	never := make(chan struct{}) // nobody ever closes this

	go func() {
		<-never                                   // blocks forever
		fmt.Println("this line is never printed") // main exits first
	}()

	var wg sync.WaitGroup
	wg.Add(1) // one goroutine to wait for
	go func() {
		defer wg.Done() // signal completion, even if the function panics or returns early
		fmt.Println("hello from a goroutine")
	}()
	wg.Wait() // block until the counter is back to zero

	// Go 1.25+: wg.Go does Add(1), go, and Done for you
	wg.Go(func() { fmt.Println("hello from wg.Go") })
	wg.Wait()

	fmt.Println("main returns: the blocked goroutine is simply killed")
}
