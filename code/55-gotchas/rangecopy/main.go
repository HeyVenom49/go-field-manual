// range gives you copies. Modifying the loop variable doesn't change the
// slice; index into the slice (or use pointers) to change elements.
// And since Go 1.22, each iteration has its own loop variable.
package main

import "fmt"

type Account struct {
	Name    string
	Balance int
}

func main() {
	accts := []Account{{"asha", 100}, {"ravi", 50}}

	for _, a := range accts {
		a.Balance += 10 // changes a copy
	}
	fmt.Println("after range-by-value:", accts)

	for i := range accts {
		accts[i].Balance += 10 // changes the element
	}
	fmt.Println("after range-by-index:", accts)

	// Maps: values aren't addressable. m["k"].Balance = 1 doesn't compile.
	m := map[string]Account{"asha": {"asha", 1}}
	acc := m["asha"]
	acc.Balance = 999
	m["asha"] = acc // read, modify, write back (or store pointers)
	fmt.Println("map after write-back:", m["asha"].Balance)

	// Go 1.22+: a fresh variable per iteration, so closures capture
	// different values. (Before 1.22 all three printed 3.)
	var fns []func() int
	for i := range 3 {
		fns = append(fns, func() int { return i })
	}
	fmt.Println("closures:", fns[0](), fns[1](), fns[2]())

	// range over an array (not a slice) copies the whole array first.
	arr := [3]int{1, 2, 3}
	for i, v := range arr {
		arr[2] = 100 // too late: range is iterating a copy
		if i == 2 {
			fmt.Println("array range saw", v, "(the copy), array now has", arr[2])
		}
	}
}
