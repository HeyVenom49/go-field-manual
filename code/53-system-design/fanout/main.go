// Fan-out for notifications: one publisher, many subscribers (WebSocket
// clients, say). Each subscriber gets its own buffered channel, and the
// publisher never blocks: if a subscriber's buffer is full, the message is
// dropped for that subscriber, and after too many drops it's disconnected.
// One slow phone on a bad network must not stall everyone else.
package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
)

type Sub struct {
	Name    string
	C       chan string
	dropped int
}

type Hub struct {
	mu       sync.Mutex
	subs     map[string]*Sub
	maxDrops int
	log      []string
}

func NewHub(maxDrops int) *Hub { return &Hub{subs: map[string]*Sub{}, maxDrops: maxDrops} }

func (h *Hub) Subscribe(name string, buffer int) *Sub {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := &Sub{Name: name, C: make(chan string, buffer)}
	h.subs[name] = s
	return s
}

// Publish delivers msg to every subscriber without ever blocking.
func (h *Hub) Publish(msg string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, name := range slices.Sorted(maps.Keys(h.subs)) { // stable order for the demo
		s := h.subs[name]
		select {
		case s.C <- msg:
		default: // buffer full: this subscriber is too slow
			s.dropped++
			if s.dropped >= h.maxDrops {
				close(s.C) // tells the subscriber's writer goroutine to hang up
				delete(h.subs, name)
				h.log = append(h.log, fmt.Sprintf("%s disconnected after %d drops (at %s)", name, s.dropped, msg))
			}
		}
	}
}

func drain(s *Sub) []string {
	var got []string
	for {
		select {
		case m, ok := <-s.C:
			if !ok {
				return append(got, "(closed)")
			}
			got = append(got, m)
		default:
			return got
		}
	}
}

func main() {
	h := NewHub(3)
	fast := h.Subscribe("laptop", 4)
	slow := h.Subscribe("phone-3g", 2) // reads rarely
	gone := h.Subscribe("tab-asleep", 2)

	var fastGot []string
	for i := 1; i <= 8; i++ {
		h.Publish(fmt.Sprintf("msg%d", i))
		fastGot = append(fastGot, drain(fast)...) // keeps up after every message
		if i == 4 {
			fmt.Println("phone-3g reads at msg4:", drain(slow))
		}
	}
	fmt.Println("laptop received:  ", strings.Join(fastGot, " "))
	fmt.Println("phone-3g received:", drain(slow))
	fmt.Println("tab-asleep:       ", drain(gone))
	for _, l := range h.log {
		fmt.Println("hub:", l)
	}

	// The same hub under real concurrency: 4 publishers, consumers draining.
	h2 := NewHub(1 << 30)
	subs := []*Sub{h2.Subscribe("a", 1024), h2.Subscribe("b", 1024)}
	var wg sync.WaitGroup
	for p := range 4 {
		wg.Go(func() {
			for i := range 100 {
				h2.Publish(fmt.Sprintf("p%d-%d", p, i))
			}
		})
	}
	wg.Wait()
	fmt.Printf("concurrent: a got %d, b got %d of 400 (buffers large enough: nothing dropped)\n",
		len(drain(subs[0])), len(drain(subs[1])))
}
