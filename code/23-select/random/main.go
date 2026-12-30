// When several cases are ready, select picks one at random (uniformly),
// so no channel can starve the others.
package main

import "fmt"

func main() {
	high := make(chan int, 1)
	low := make(chan int, 1)
	counts := map[string]int{}

	for range 1000 {
		high <- 1 // both channels are ready on every iteration
		low <- 1
		select {
		case <-high:
			counts["high"]++
			<-low // drain the other so both are empty again
		case <-low:
			counts["low"]++
			<-high
		}
	}
	fmt.Println("both cases chosen:", counts["high"] > 0 && counts["low"] > 0)
	fmt.Println("roughly even (each 400-600):", counts["high"] > 400 && counts["low"] > 400)
}
