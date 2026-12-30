// One generic function replaces many copies that differ only in types.
package main

import (
	"fmt"
	"strings"
)

// Map applies f to every element. T and U are type parameters.
func Map[T, U any](items []T, f func(T) U) []U {
	out := make([]U, 0, len(items))
	for _, it := range items {
		out = append(out, f(it))
	}
	return out
}

func Filter[T any](items []T, keep func(T) bool) []T {
	var out []T
	for _, it := range items {
		if keep(it) {
			out = append(out, it)
		}
	}
	return out
}

type User struct {
	ID     int
	Email  string
	Active bool
}

func main() {
	users := []User{{1, "asha@x.io", true}, {2, "ravi@x.io", false}, {3, "meera@x.io", true}}

	active := Filter(users, func(u User) bool { return u.Active }) // T inferred as User
	ids := Map(active, func(u User) int { return u.ID })           // T=User, U=int
	emails := Map(active, func(u User) string { return strings.ToUpper(u.Email) })

	fmt.Println(ids, emails)
	fmt.Println(Map[int, string]([]int{1, 2}, func(n int) string { return fmt.Sprint(n * 10) })) // explicit
}
