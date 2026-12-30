// Go always passes arguments by value (a copy). Pointers let a function change the caller's data.
package main

import "fmt"

type Account struct {
	Owner   string
	Balance int64
}

func depositCopy(a Account, amt int64) { a.Balance += amt } // changes a copy

func deposit(a *Account, amt int64) { a.Balance += amt } // changes the original via pointer

func addTag(tags []string) { tags[0] = "VIP" } // the slice header is copied, the array is shared

func main() {
	acc := Account{Owner: "asha", Balance: 100}

	depositCopy(acc, 50)
	fmt.Println("after depositCopy:", acc.Balance)

	deposit(&acc, 50)
	fmt.Println("after deposit:    ", acc.Balance)

	tags := []string{"new", "mobile"}
	addTag(tags)
	fmt.Println("tags:", tags, "(slices share their backing array, see topic 9)")
}
