// A canonicalizing cache with weak pointers: entries are shared while in use,
// but the cache itself doesn't keep them alive. runtime.AddCleanup (Go 1.24+)
// removes the map entry after the GC frees the value.
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
	"weak"
)

type Template struct {
	Name string
	Body [1 << 16]byte
}

type Cache struct {
	mu      sync.Mutex
	entries map[string]weak.Pointer[Template]
	removed chan string
}

func (c *Cache) Get(name string) *Template {
	c.mu.Lock()
	defer c.mu.Unlock()
	if wp, ok := c.entries[name]; ok {
		if t := wp.Value(); t != nil {
			return t // still alive somewhere: share it
		}
	}
	t := &Template{Name: name} // pretend this is expensive to parse
	c.entries[name] = weak.Make(t)
	runtime.AddCleanup(t, func(n string) { // runs after t is collected
		c.mu.Lock()
		delete(c.entries, n)
		c.mu.Unlock()
		c.removed <- n
	}, name)
	return t
}

func main() {
	c := &Cache{entries: map[string]weak.Pointer[Template]{}, removed: make(chan string, 1)}

	a := c.Get("invoice")
	b := c.Get("invoice")
	fmt.Println("same template shared:", a == b)

	a, b = nil, nil // nobody uses it anymore
	runtime.GC()
	select {
	case n := <-c.removed:
		fmt.Println("cleanup removed:", n)
	case <-time.After(2 * time.Second):
		fmt.Println("cleanup did not run")
	}
	c.mu.Lock()
	fmt.Println("entries left:", len(c.entries))
	c.mu.Unlock()
}
