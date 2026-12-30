// for is Go's only loop keyword. It covers every kind of loop.
package main

import "fmt"

func main() {
	// 1. classic three-part loop
	for i := 0; i < 3; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println("<- classic")

	// 2. "while" loop: just a condition
	n := 1
	for n < 100 {
		n *= 3
	}
	fmt.Println("first power of 3 >= 100:", n)

	// 3. infinite loop with break
	attempts := 0
	for {
		attempts++
		if attempts == 4 {
			break
		}
	}
	fmt.Println("attempts:", attempts)

	// 4. range over an int (Go 1.22+)
	for i := range 3 {
		fmt.Print(i, " ")
	}
	fmt.Println("<- range 3")

	// 5. range over a slice: index and a COPY of the element
	queue := []string{"email", "sms", "push"}
	for i, job := range queue {
		if job == "sms" {
			continue // skip to the next iteration
		}
		fmt.Printf("%d:%s ", i, job)
	}
	fmt.Println()

	// 6. range over a string yields runes (characters), not bytes
	for i, r := range "₹50" {
		fmt.Printf("byte %d = %q  ", i, r)
	}
	fmt.Println()

	// 7. range over a map: order is random, so here we only count
	stock := map[string]int{"apple": 3, "pear": 0}
	total := 0
	for _, qty := range stock {
		total += qty
	}
	fmt.Println("total stock:", total)
}
