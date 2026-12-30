// A swapped layout compiles, and go vet catches it.
package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println(time.Now().Format("2006-02-01")) // day and month swapped
}
