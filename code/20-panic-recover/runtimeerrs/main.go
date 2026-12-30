// The runtime panics on programmer errors. These are runtime.Error values.
package main

import (
	"errors"
	"fmt"
	"runtime"
)

type User struct{ Name string }

func try(name string, f func()) {
	defer func() {
		r := recover()
		var re runtime.Error
		isRuntime := false
		if err, ok := r.(error); ok {
			isRuntime = errors.As(err, &re)
		}
		fmt.Printf("%-18s → %v (runtime.Error: %v)\n", name, r, isRuntime)
	}()
	f()
}

func main() {
	var items []int
	var counts map[string]int
	var u *User
	var v any = "text"
	zero := 0

	try("index", func() { _ = items[3] })
	try("nil map write", func() { counts["a"] = 1 })
	try("nil pointer", func() { _ = u.Name })
	try("type assertion", func() { _ = v.(int) })
	try("divide by zero", func() { _ = 10 / zero })
	try("explicit panic", func() { panic(errors.New("custom")) })
}
