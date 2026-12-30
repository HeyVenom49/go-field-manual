package trace

import (
	"slices"
	"testing"
)

func work(log *[]string) {
	defer Trace(log, "work")()
	*log = append(*log, "working")
}

func outer(log *[]string) {
	defer Trace(log, "outer")()
	work(log)
}

func TestTrace(t *testing.T) {
	var log []string
	work(&log)
	want := []string{"enter work", "working", "exit work"}
	if !slices.Equal(log, want) {
		t.Fatalf("log = %q, want %q", log, want)
	}
}

func TestTraceNested(t *testing.T) {
	var log []string
	outer(&log)
	want := []string{"enter outer", "enter work", "working", "exit work", "exit outer"}
	if !slices.Equal(log, want) {
		t.Fatalf("log = %q, want %q", log, want)
	}
}
