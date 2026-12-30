// Four Printf mistakes. They compile, and go vet catches every one.
package main

import "fmt"

func main() {
	fmt.Printf("%d\n", "seven") // wrong type
	fmt.Printf("%d %d\n", 1)    // missing argument
	fmt.Printf("%d\n", 1, 2)    // extra argument
	fmt.Printf("%!\n")          // unknown verb
}
