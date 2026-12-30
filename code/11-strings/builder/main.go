// Build strings efficiently with strings.Builder; += copies the whole string every time.
package main

import (
	"fmt"
	"strings"
)

type Order struct {
	ID     int
	Email  string
	Amount int
}

func toCSV(orders []Order) string {
	var b strings.Builder
	b.Grow(len(orders) * 32) // optional: reserve space up front
	b.WriteString("id,email,amount\n")
	for _, o := range orders {
		fmt.Fprintf(&b, "%d,%s,%d.%02d\n", o.ID, o.Email, o.Amount/100, o.Amount%100)
	}
	return b.String()
}

func main() {
	orders := []Order{{1, "asha@x.io", 49900}, {2, "ravi@x.io", 1250}}
	fmt.Print(toCSV(orders))

	// Joining a slice is even simpler
	tags := []string{"go", "backend", "api"}
	fmt.Println(strings.Join(tags, ", "))
}
