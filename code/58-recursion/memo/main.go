// Naive recursive Fibonacci recomputes the same values over and over.
// Remembering answers (memoization) turns exponential work into linear.
package main

import "fmt"

var calls int

func fib(n int) int {
	calls++
	if n < 2 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

func fibMemo(n int, memo map[int]int) int {
	calls++
	if n < 2 {
		return n
	}
	if v, ok := memo[n]; ok {
		return v
	}
	v := fibMemo(n-1, memo) + fibMemo(n-2, memo)
	memo[n] = v
	return v
}

// fibLoop needs no recursion at all: often the best answer.
func fibLoop(n int) int {
	a, b := 0, 1
	for range n {
		a, b = b, a+b
	}
	return a
}

func main() {
	for _, n := range []int{10, 20, 30} {
		calls = 0
		v := fib(n)
		naive := calls
		calls = 0
		fibMemo(n, map[int]int{})
		fmt.Printf("fib(%d) = %-7d naive calls: %-8d memoized calls: %d\n", n, v, naive, calls)
	}
	fmt.Println("fib(90) with a loop:", fibLoop(90))
}
