// Package runtimeinfo describes how the Go runtime is set up, for the
// shop's first log line.
package runtimeinfo

import (
	"fmt"
	"math"
	"runtime"
	"runtime/debug"
)

// Describe returns one line such as
// "go=go1.27.5 gomaxprocs=2 numcpu=10 memlimit=268435456".
//
// In a container with a CPU limit, gomaxprocs is lower than numcpu: since
// Go 1.25 the runtime reads the container's limit and sets GOMAXPROCS to
// match. Seeing both numbers at startup tells you which one you got.
func Describe() string {
	limit := debug.SetMemoryLimit(-1) // a negative value reads the limit without changing it
	ml := fmt.Sprint(limit)
	if limit == math.MaxInt64 {
		ml = "none"
	}
	return fmt.Sprintf("go=%s gomaxprocs=%d numcpu=%d memlimit=%s",
		runtime.Version(), runtime.GOMAXPROCS(0), runtime.NumCPU(), ml)
}
