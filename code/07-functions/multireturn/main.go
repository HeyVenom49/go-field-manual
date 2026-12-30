// Functions can return several values. The last one is usually an error.
package main

import (
	"errors"
	"fmt"
)

var ErrInsufficientFunds = errors.New("insufficient funds")

// withdraw returns the new balance and an error. Parameters of the same type can share it.
func withdraw(balance, amount int64) (int64, error) {
	if amount > balance {
		return balance, ErrInsufficientFunds
	}
	return balance - amount, nil
}

// Named results document what is returned and start at their zero values.
func split(totalCents int64, people int64) (each, remainder int64) {
	each = totalCents / people
	remainder = totalCents % people
	return // a "naked" return: returns each and remainder. Fine in short functions only.
}

func main() {
	bal, err := withdraw(5000, 7000)
	if err != nil {
		fmt.Println("error:", err, "| balance stays", bal)
	}

	bal, err = withdraw(5000, 1200)
	fmt.Println("new balance:", bal, "err:", err)

	each, rest := split(10000, 3)
	fmt.Println("each pays", each, "remainder", rest)

	_, rest = split(100, 7) // _ discards a value you don't need
	fmt.Println("remainder only:", rest)
}
