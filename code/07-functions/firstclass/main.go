// Functions are values: store them in variables, maps and struct fields; pass and return them.
package main

import (
	"fmt"
	"sort"
	"strings"
)

// A named function type makes signatures readable.
type Discount func(totalCents int) int

func tenPercent(t int) int { return t - t/10 }
func flat100(t int) int    { return max(0, t-100) }

func apply(total int, d Discount) int { return d(total) }

func main() {
	fmt.Println("10% off 5000:", apply(5000, tenPercent))
	fmt.Println("flat 100 off:", apply(5000, flat100))

	// An anonymous function passed inline
	fmt.Println("half price: ", apply(5000, func(t int) int { return t / 2 }))

	// A map from command name to handler: a tiny router
	commands := map[string]func(args []string) string{
		"upper": func(a []string) string { return strings.ToUpper(strings.Join(a, " ")) },
		"count": func(a []string) string { return fmt.Sprint(len(a), " words") },
	}
	names := make([]string, 0, len(commands))
	for name := range commands {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Printf("%s -> %s\n", name, commands[name]([]string{"ship", "it"}))
	}

	// The standard library takes functions too: sort by a custom rule
	orders := []int{300, 100, 200}
	sort.Slice(orders, func(i, j int) bool { return orders[i] > orders[j] })
	fmt.Println("sorted desc:", orders)
}
