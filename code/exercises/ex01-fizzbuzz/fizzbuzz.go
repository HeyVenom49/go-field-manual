// Package fizzbuzz is exercise 01.
package fizzbuzz

import "strconv"

// FizzBuzz returns the numbers 1 to n as strings, with multiples of 3
// replaced by "Fizz", multiples of 5 by "Buzz", and multiples of both by
// "FizzBuzz". n <= 0 gives an empty slice.
func FizzBuzz(n int) []string {
	out := make([]string, 0, max(n, 0))
	for i := 1; i <= n; i++ {
		switch {
		case i%15 == 0:
			out = append(out, "FizzBuzz")
		case i%3 == 0:
			out = append(out, "Fizz")
		case i%5 == 0:
			out = append(out, "Buzz")
		default:
			out = append(out, strconv.Itoa(i))
		}
	}
	return out
}
