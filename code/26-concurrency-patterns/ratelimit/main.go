// Rate limiting with a Ticker: at most one outgoing call per interval,
// e.g. a partner API that allows 50 requests per second.
package main

import (
	"fmt"
	"time"
)

func main() {
	const interval = 20 * time.Millisecond // 50 per second
	limiter := time.NewTicker(interval)
	defer limiter.Stop()

	start := time.Now()
	for i := 1; i <= 5; i++ {
		<-limiter.C // wait for the next token
		fmt.Println("sent SMS", i)
	}
	elapsed := time.Since(start)
	// 5 calls need at least 5 intervals (100ms); allow generous slack.
	fmt.Println("respected the limit (took ≥ 90ms):", elapsed >= 90*time.Millisecond)
}
