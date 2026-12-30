// Copying a sync.Mutex (here by passing a struct by value) copies its
// locked/unlocked state and breaks mutual exclusion. go vet catches it.
package main

import (
	"fmt"
	"sync"
)

type Stats struct {
	mu   sync.Mutex
	hits int
}

func (s Stats) Hit() { // value receiver: copies the mutex
	s.mu.Lock()
	s.hits++
	s.mu.Unlock()
}

func report(s Stats) { fmt.Println(s.hits) } // passes a copy

func main() {
	var s Stats
	s.Hit()
	report(s)
}
