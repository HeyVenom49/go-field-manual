// Arithmetic operators, integer division and the remainder operator.
package main

import "fmt"

func main() {
	fmt.Println("7 / 2   =", 7/2)   // integer division truncates toward zero
	fmt.Println("-7 / 2  =", -7/2)  // -3, not -4
	fmt.Println("7 % 3   =", 7%3)   // remainder
	fmt.Println("-7 % 3  =", -7%3)  // sign follows the dividend: -1
	fmt.Println("7.0 / 2 =", 7.0/2) // floats divide normally
	fmt.Println("2 + 3*4 =", 2+3*4) // * binds tighter than +
	fmt.Println("1 << 10 =", 1<<10) // shift left: multiply by 2^10
	fmt.Println("\"go\" + \"lang\" =", "go"+"lang")

	count := 10
	count += 5 // compound assignment: also -=, *=, /=, %=, <<=, &= ...
	count++    // a statement, not an expression: x := count++ won't compile
	fmt.Println("count =", count)

	// Wrap-around index with %: a round-robin load balancer
	servers := []string{"api-1", "api-2", "api-3"}
	for req := range 5 {
		fmt.Printf("request %d -> %s\n", req, servers[req%len(servers)])
	}
}
