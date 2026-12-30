// Comparison and logical operators; short-circuiting; Go has no ternary operator.
package main

import "fmt"

type User struct {
	Name    string
	IsAdmin bool
}

func expensiveCheck() bool {
	fmt.Println("  (expensiveCheck ran)")
	return true
}

func main() {
	var u *User // nil

	// && stops at the first false, so u.IsAdmin is never evaluated on a nil pointer.
	if u != nil && u.IsAdmin {
		fmt.Println("admin")
	} else {
		fmt.Println("not an admin (and no nil-pointer panic)")
	}

	// || stops at the first true.
	fmt.Println("true || expensiveCheck():")
	_ = true || expensiveCheck()
	fmt.Println("false || expensiveCheck():")
	_ = false || expensiveCheck()

	// No ternary: write an if/else (often with a default first)
	stock := 0
	label := "in stock"
	if stock == 0 {
		label = "sold out"
	}
	fmt.Println("label:", label)

	// == works on comparable values of the SAME type
	a, b := User{"asha", false}, User{"asha", false}
	fmt.Println("structs equal:", a == b)
}
