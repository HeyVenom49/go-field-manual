// Type assertions and type switches get the concrete value back out of an interface.
package main

import (
	"fmt"
	"strconv"
)

type NotFoundError struct{ ID int }

func (e NotFoundError) Error() string { return "not found: " + strconv.Itoa(e.ID) }

func describe(v any) string {
	switch x := v.(type) { // x has the concrete type inside each case
	case nil:
		return "nil"
	case int:
		return "int, doubled: " + strconv.Itoa(x*2)
	case string:
		return "string of length " + strconv.Itoa(len(x))
	case error:
		return "an error: " + x.Error()
	case fmt.Stringer:
		return "a Stringer: " + x.String()
	default:
		return fmt.Sprintf("something else: %T", x)
	}
}

func main() {
	var v any = "hello"

	s, ok := v.(string) // comma-ok: safe, ok is false if the type doesn't match
	fmt.Println(s, ok)

	n, ok := v.(int)
	fmt.Println(n, ok) // zero value and false, no panic

	for _, x := range []any{nil, 21, "gopher", NotFoundError{7}, 3.5} {
		fmt.Println(describe(x))
	}

	defer func() { fmt.Println("recovered:", recover()) }()
	_ = v.(int) // single-value form panics on mismatch
}
