// sync.Pool reuses temporary objects (like buffers) to cut allocations in hot
// paths. Pooled objects may be dropped at any GC: never store state you need.
package main

import (
	"bytes"
	"fmt"
	"sync"
)

var bufPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) }, // called when the pool is empty
}

func renderInvoice(id, cents int) string {
	buf := bufPool.Get().(*bytes.Buffer)
	defer func() {
		buf.Reset() // clean it before giving it back
		bufPool.Put(buf)
	}()
	fmt.Fprintf(buf, "INVOICE #%d: ₹%d.%02d", id, cents/100, cents%100)
	return buf.String() // copy out: buf will be reused
}

func main() {
	for i, amount := range []int{49900, 1250, 79900} {
		fmt.Println(renderInvoice(1000+i, amount))
	}
}
