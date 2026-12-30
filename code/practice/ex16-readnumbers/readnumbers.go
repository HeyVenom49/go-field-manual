// Package readnumbers is exercise 16.
package readnumbers

import "io"

// ReadNumbers reads whitespace-separated integers from r, across any number of
// lines. A token that isn't an integer stops reading with an error that
// quotes the token.
func ReadNumbers(r io.Reader) ([]int, error) {
	panic("TODO: bufio.Scanner with bufio.ScanWords, then strconv.Atoi")
}
