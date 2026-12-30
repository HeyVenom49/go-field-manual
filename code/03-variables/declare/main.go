// The ways to declare variables in Go.
package main

import "fmt"

var appName = "orders-api" // package level: must use var (no := outside functions)

func main() {
	var retries int = 3       // full form: name, type, value
	var region = "ap-south-1" // type inferred from the value (string)
	var timeoutSec int        // no value: gets the zero value, 0

	port := 8080 // short declaration: only inside functions, type inferred

	var (
		host  = "localhost"
		debug = false
	)

	userID, email := 42, "asha@example.com" // declare several at once

	a, b := 1, 2
	a, b = b, a // swap without a temp variable: right side is evaluated first

	fmt.Println(appName, retries, region, timeoutSec, port)
	fmt.Println(host, debug, userID, email)
	fmt.Println("swapped:", a, b)
	fmt.Printf("port has type %T, region has type %T\n", port, region)
}
