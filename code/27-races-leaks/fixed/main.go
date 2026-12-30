// The race fixed: the shared field is only touched under a mutex.
// `go run -race` reports nothing for this version.
package main

import (
	"fmt"
	"sync"
)

type Sessions struct {
	mu     sync.Mutex
	active int
}

func (s *Sessions) Inc() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.active++
}

func main() {
	s := &Sessions{}
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(s.Inc)
	}
	wg.Wait()
	fmt.Println("active sessions:", s.active)
}
