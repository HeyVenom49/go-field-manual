// sync.Once runs initialization exactly once, even when many goroutines race
// to trigger it. sync.OnceValue (Go 1.21+) also returns the value.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type DB struct{ DSN string }

var connects atomic.Int32

// getDB lazily opens the pool on first use and returns the same one afterwards.
var getDB = sync.OnceValue(func() *DB {
	connects.Add(1) // pretend this is an expensive connect
	return &DB{DSN: "postgres://orders"}
})

func main() {
	var wg sync.WaitGroup
	pools := make([]*DB, 50)
	for i := range 50 { // 50 requests arrive at once on a cold start
		wg.Go(func() { pools[i] = getDB() })
	}
	wg.Wait()

	same := true
	for _, p := range pools {
		same = same && p == pools[0]
	}
	fmt.Println("connect calls:", connects.Load(), "| everyone got the same pool:", same)

	var once sync.Once
	for range 3 {
		once.Do(func() { fmt.Println("migrations ran") }) // printed once
	}
}
