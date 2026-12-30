// Allocation churn for the gctrace demo: lots of short-lived garbage.
// Run with: GODEBUG=gctrace=1 go run ./29-garbage-collector/churn
package main

import "fmt"

var keep [][]byte

func main() {
	total := 0
	for i := range 200_000 {
		buf := make([]byte, 1024) // 1 KB of garbage per iteration
		total += len(buf)
		if i%20_000 == 0 {
			keep = append(keep, buf) // keep a few alive
		}
	}
	fmt.Println("allocated MB:", total>>20, "| kept:", len(keep))
}
