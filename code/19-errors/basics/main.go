// Errors are ordinary values returned as the last result. Check them right away.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

func parseQuantity(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		// add context and wrap the cause with %w
		return 0, fmt.Errorf("parse quantity %q: %w", s, err)
	}
	if n <= 0 {
		return 0, errors.New("quantity must be positive") // a simple error value
	}
	return n, nil
}

func main() {
	for _, in := range []string{"3", "abc", "-1"} {
		n, err := parseQuantity(in)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println("ok:", n)
	}

	// The wrapped cause is still inspectable
	_, err := parseQuantity("abc")
	var numErr *strconv.NumError
	fmt.Println("is a NumError?", errors.As(err, &numErr), "| func:", numErr.Func)
	fmt.Println("is ErrSyntax?", errors.Is(err, strconv.ErrSyntax))
}
