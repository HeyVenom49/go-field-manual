// Initialization order inside one package:
// package-level variables first (in dependency order), then init() functions
// in the order they appear, then main().
package main

import "fmt"

var config = load("config") // runs before any init()

var dbURL = build(config) // depends on config, so it is initialized after it

func load(name string) string {
	fmt.Println("1. package var:", name)
	return "prod"
}

func build(env string) string {
	fmt.Println("2. package var: dbURL for", env)
	return "postgres://" + env + "-db:5432"
}

func init() {
	fmt.Println("3. first init()")
}

func init() { // a package may have several init functions
	fmt.Println("4. second init()")
}

func main() {
	fmt.Println("5. main() runs with", dbURL)
}
