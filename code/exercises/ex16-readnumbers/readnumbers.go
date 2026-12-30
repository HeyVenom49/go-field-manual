// Package readnumbers is exercise 16.
package readnumbers

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

// ReadNumbers reads whitespace-separated integers from r, across any number of
// lines. A token that isn't an integer stops reading with an error that
// quotes the token.
func ReadNumbers(r io.Reader) ([]int, error) {
	sc := bufio.NewScanner(r)
	sc.Split(bufio.ScanWords) // one token per Scan, whatever the whitespace
	var nums []int
	for sc.Scan() {
		n, err := strconv.Atoi(sc.Text())
		if err != nil {
			return nil, fmt.Errorf("bad number %q: %w", sc.Text(), err)
		}
		nums = append(nums, n)
	}
	return nums, sc.Err() // a read error, if any
}
