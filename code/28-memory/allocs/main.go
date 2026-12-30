// Counting heap allocations with testing.AllocsPerRun. Fewer allocations
// means less work for the garbage collector in hot paths.
package main

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

var sink []int
var sinkS string

func main() {
	growing := testing.AllocsPerRun(100, func() {
		var ids []int // starts with no capacity: append reallocates as it grows
		for i := range 1000 {
			ids = append(ids, i)
		}
		sink = ids
	})
	prealloc := testing.AllocsPerRun(100, func() {
		ids := make([]int, 0, 1000) // one allocation of the right size
		for i := range 1000 {
			ids = append(ids, i)
		}
		sink = ids
	})
	fmt.Println("append without capacity: several allocations:", growing > 5)
	fmt.Println("make with capacity:", prealloc, "allocation")

	concat := testing.AllocsPerRun(100, func() {
		s := ""
		for i := range 50 {
			s += strconv.Itoa(i) + "," // each += builds a new string
		}
		sinkS = s
	})
	builder := testing.AllocsPerRun(100, func() {
		var b strings.Builder
		b.Grow(256) // reserve once
		for i := range 50 {
			b.WriteString(strconv.Itoa(i))
			b.WriteByte(',')
		}
		sinkS = b.String()
	})
	fmt.Println("string += in a loop: at least 50 allocations:", concat >= 50)
	fmt.Println("strings.Builder with Grow:", builder, "allocation")
}
