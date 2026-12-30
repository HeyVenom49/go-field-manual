// BROKEN ON PURPOSE: main waits on a channel nobody will ever send on.
// The runtime notices every goroutine is blocked and crashes the program.
package main

import "fmt"

func main() {
	results := make(chan string)
	fmt.Println("waiting for a result…")
	<-results // no other goroutine exists to send: deadlock
}
