// if with an init statement: the variable exists only inside the if/else chain.
package main

import (
	"errors"
	"fmt"
)

type Order struct {
	ID    int
	Total int // in cents
}

func validate(o Order) error {
	if o.Total <= 0 {
		return errors.New("total must be positive")
	}
	return nil
}

func main() {
	orders := []Order{{ID: 1, Total: 4999}, {ID: 2, Total: 0}}
	for _, o := range orders {
		if err := validate(o); err != nil { // err is scoped to this if/else
			fmt.Printf("order %d rejected: %v\n", o.ID, err)
		} else if o.Total > 100_000 {
			fmt.Printf("order %d needs manual review\n", o.ID)
		} else {
			fmt.Printf("order %d accepted\n", o.ID)
		}
	}
	// fmt.Println(err) // compile error: undefined: err
}
