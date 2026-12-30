// := declares new variables in the current scope. Inside an if/for block it
// can silently create a second `err` (or any name) that shadows the outer
// one, so the outer variable never gets set.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

func parseAll(inputs []string) (total int, err error) {
	for _, s := range inputs {
		n, err := strconv.Atoi(s) // new err shadows the named result!
		if err != nil {
			break // leaves the loop... and the outer err is still nil
		}
		total += n
	}
	return total, err
}

func parseAllFixed(inputs []string) (total int, err error) {
	for _, s := range inputs {
		var n int
		n, err = strconv.Atoi(s) // assigns the outer err
		if err != nil {
			return total, fmt.Errorf("parse %q: %w", s, err)
		}
		total += n
	}
	return total, nil
}

var errNotFound = errors.New("not found")

func find(ok bool) (string, error) {
	if !ok {
		return "", errNotFound
	}
	return "value", nil
}

func main() {
	fmt.Println(parseAll([]string{"1", "2", "x", "4"}))
	fmt.Println(parseAllFixed([]string{"1", "2", "x", "4"}))

	// Shadowing in if-else chains:
	v := "default"
	if ok := true; ok {
		v, err := find(false) // new v and err, only inside this block
		_ = v
		fmt.Println("inner err:", err)
	}
	fmt.Println("outer v unchanged:", v)
}
