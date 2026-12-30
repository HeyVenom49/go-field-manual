// := inside an inner block declares a NEW variable that hides (shadows) the outer one.
package main

import (
	"errors"
	"fmt"
)

func charge(amount int) (string, error) {
	if amount <= 0 {
		return "", errors.New("invalid amount")
	}
	return "txn_123", nil
}

func buggy(amount int) error {
	var err error
	if amount > 0 {
		id, err := charge(-1) // BUG: this err is a new variable scoped to the if block
		_ = id
		_ = err
	}
	return err // always the outer err, which is still nil
}

func fixed(amount int) error {
	var err error
	if amount > 0 {
		var id string
		id, err = charge(-1) // plain = assigns to the outer err
		_ = id
	}
	return err
}

func main() {
	fmt.Println("buggy returns:", buggy(100))
	fmt.Println("fixed returns:", fixed(100))
}
