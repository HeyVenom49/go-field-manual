// The GC frees what is unreachable from the roots (globals, goroutine stacks,
// registers). A weak pointer (Go 1.24+) lets us observe that without keeping
// the object alive.
package main

import (
	"fmt"
	"runtime"
	"weak"
)

type Session struct {
	User string
	Data [1 << 16]byte // 64 KB so it lives in its own heap block
}

var active *Session // a root: anything reachable from here stays alive

func main() {
	active = &Session{User: "asha"}
	tmp := &Session{User: "ravi"}

	wActive := weak.Make(active)
	wTmp := weak.Make(tmp)
	tmp = nil // drop the only strong reference to ravi's session

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	runtime.GC() // force a full collection (never needed in real code)
	runtime.ReadMemStats(&after)

	fmt.Println("GC cycles ran:", after.NumGC > before.NumGC)
	fmt.Println("asha (reachable from a global) alive:", wActive.Value() != nil)
	fmt.Println("ravi (unreachable) alive:", wTmp.Value() != nil)
	runtime.KeepAlive(active)
}
