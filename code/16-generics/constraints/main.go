// Constraints say which types a type parameter accepts and which operations are allowed.
package main

import (
	"cmp"
	"fmt"
)

// Number allows any type whose underlying type is one of these (the ~ means "underlying").
type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](xs []T) T {
	var total T // zero value of T
	for _, x := range xs {
		total += x // + is allowed because every type in Number supports it
	}
	return total
}

// cmp.Ordered = all types supporting < <= > >= (ints, floats, strings)
func MaxOf[T cmp.Ordered](xs ...T) T {
	m := xs[0]
	for _, x := range xs[1:] {
		m = max(m, x)
	}
	return m
}

// comparable = types usable with == and as map keys
func Dedupe[T comparable](xs []T) []T {
	seen := make(map[T]struct{}, len(xs))
	var out []T
	for _, x := range xs {
		if _, ok := seen[x]; !ok {
			seen[x] = struct{}{}
			out = append(out, x)
		}
	}
	return out
}

type Cents int64 // a named type: works with Number thanks to ~int64

func main() {
	fmt.Println(Sum([]int{1, 2, 3}), Sum([]float64{0.5, 0.25}))
	fmt.Println(Sum([]Cents{49900, 1250}))
	fmt.Println(MaxOf(3, 9, 4), MaxOf("pear", "apple", "zucchini"))
	fmt.Println(Dedupe([]string{"go", "js", "go", "sql", "js"}))
	// Sum([]string{"a"}) // compile error: string does not satisfy Number
}
