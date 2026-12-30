// A recursive function calls itself on a smaller input until it reaches a
// base case. The indentation shows each call waiting for the one below it.
package main

import (
	"fmt"
	"strings"
)

func fact(n, depth int) int {
	pad := strings.Repeat("  ", depth)
	fmt.Printf("%sfact(%d) called\n", pad, n)
	if n <= 1 { // base case: stops the recursion
		fmt.Printf("%sfact(%d) returns 1 (base case)\n", pad, n)
		return 1
	}
	r := n * fact(n-1, depth+1) // recursive case: a smaller problem
	fmt.Printf("%sfact(%d) returns %d\n", pad, n, r)
	return r
}

// sumDigits is another classic: the last digit plus the sum of the rest.
func sumDigits(n int) int {
	if n < 10 {
		return n
	}
	return n%10 + sumDigits(n/10)
}

func main() {
	fmt.Println("result:", fact(4, 0))
	fmt.Println("sumDigits(98765) =", sumDigits(98765))
}
