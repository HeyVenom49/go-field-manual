// A Mutex makes the read-modify-write a critical section: one goroutine at a time.
package main

import (
	"fmt"
	"sync"
)

// Stats counts requests per endpoint for a whole server.
type Stats struct {
	mu   sync.Mutex // guards hits; keep it next to the data it protects
	hits map[string]int
}

func (s *Stats) Hit(path string) {
	s.mu.Lock()
	defer s.mu.Unlock() // unlocks even if the code below panics
	s.hits[path]++
}

func (s *Stats) Get(path string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hits[path]
}

func main() {
	s := &Stats{hits: map[string]int{}}
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() {
			for range 1000 {
				s.Hit("/orders")
			}
		})
	}
	wg.Wait()
	fmt.Println("expected 1000000, got", s.Get("/orders"))
}
