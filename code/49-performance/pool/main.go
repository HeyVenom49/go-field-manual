// sync.Pool reuses temporary objects (here, buffers) across requests, so
// a hot path stops allocating a fresh one each time. Objects in a pool can
// be dropped at any GC, so it's a cache, never a place to keep state.
package main

import (
	"bytes"
	"fmt"
	"strconv"
	"sync"
	"testing"
)

type Event struct {
	ID    int
	Kind  string
	Short string
}

var bufPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

func render(buf *bytes.Buffer, e Event) {
	buf.WriteString(`{"id":`)
	buf.WriteString(strconv.Itoa(e.ID))
	buf.WriteString(`,"kind":"`)
	buf.WriteString(e.Kind)
	buf.WriteString(`","short":"`)
	buf.WriteString(e.Short)
	buf.WriteString(`"}`)
}

var out []byte // where the bytes go (a socket, a file) in real code

// writeFresh allocates a new buffer (and grows it) for every event.
func writeFresh(e Event) {
	buf := new(bytes.Buffer)
	render(buf, e)
	out = append(out[:0], buf.Bytes()...)
}

// writePooled borrows a buffer, resets it, and puts it back when done.
func writePooled(e Event) {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset() // a pooled object still holds its last user's data
	render(buf, e)
	out = append(out[:0], buf.Bytes()...)
	bufPool.Put(buf) // only after we're done: never use buf after Put
}

func main() {
	e := Event{ID: 42, Kind: "click", Short: "abc123"}
	writeFresh(e)
	a := string(out)
	writePooled(e)
	fmt.Println("output:", string(out))
	fmt.Println("same output:", a == string(out))

	out = make([]byte, 0, 256)
	fresh := testing.AllocsPerRun(1000, func() { writeFresh(e) })
	pooled := testing.AllocsPerRun(1000, func() { writePooled(e) })
	fmt.Printf("fresh: %.0f allocs per event, pooled: %.0f\n", fresh, pooled)
}
