// A deferred closure can read and change named results: used to wrap errors
// and to turn a panic into an error at an API boundary.
package main

import (
	"errors"
	"fmt"
)

func loadUser(id int) (name string, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("loadUser(%d): %w", id, err) // decorate every error path once
		}
	}()
	if id <= 0 {
		return "", errors.New("invalid id")
	}
	return "asha", nil
}

func safeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil { // recover only works inside a deferred function
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	return a / b, nil // panics when b == 0
}

func main() {
	fmt.Println(loadUser(7))
	fmt.Println(loadUser(-1))
	fmt.Println(safeDivide(10, 2))
	fmt.Println(safeDivide(1, 0))
}
