// A buggy iterator that ignores yield's return value panics when the loop breaks.
package main

import "fmt"

func badNumbers(yield func(int) bool) {
	for i := range 5 {
		yield(i) // BUG: result ignored, keeps calling after the loop body said stop
	}
}

func goodNumbers(yield func(int) bool) {
	for i := range 5 {
		if !yield(i) {
			return
		}
	}
}

func firstOver(seq func(func(int) bool), limit int) (found int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("panic:", r)
		}
	}()
	for n := range seq {
		if n > limit {
			return n
		}
	}
	return -1
}

func main() {
	fmt.Println("good:", firstOver(goodNumbers, 1))
	fmt.Println("bad:", firstOver(badNumbers, 1))
}
