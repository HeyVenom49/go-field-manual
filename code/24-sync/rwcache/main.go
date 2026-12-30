// RWMutex: many readers at once, writers get exclusive access.
// Good for read-mostly data such as feature flags or config.
package main

import (
	"fmt"
	"sync"
)

type Flags struct {
	mu    sync.RWMutex
	flags map[string]bool
}

func (f *Flags) Enabled(name string) bool {
	f.mu.RLock() // shared lock: other readers can hold it too
	defer f.mu.RUnlock()
	return f.flags[name]
}

func (f *Flags) Set(name string, on bool) {
	f.mu.Lock() // exclusive: waits for readers to finish, blocks new ones
	defer f.mu.Unlock()
	f.flags[name] = on
}

func main() {
	f := &Flags{flags: map[string]bool{"new-checkout": false}}

	var wg sync.WaitGroup
	var mu sync.Mutex
	seenOn := 0
	f.Set("new-checkout", true) // an admin flips the flag
	for range 500 {             // 500 concurrent requests read it
		wg.Go(func() {
			if f.Enabled("new-checkout") {
				mu.Lock()
				seenOn++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	fmt.Println("requests that saw the flag on:", seenOn)
}
