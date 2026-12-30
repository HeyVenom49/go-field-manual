package runtimeinfo

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
)

func TestDescribe(t *testing.T) {
	got := Describe()
	for _, want := range []string{
		"go=" + runtime.Version(),
		fmt.Sprintf("gomaxprocs=%d", runtime.GOMAXPROCS(0)),
		fmt.Sprintf("numcpu=%d", runtime.NumCPU()),
		"memlimit=",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Describe() = %q, missing %q", got, want)
		}
	}
}
