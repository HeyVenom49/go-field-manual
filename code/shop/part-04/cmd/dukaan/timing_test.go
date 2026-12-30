package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestTimed(t *testing.T) {
	var lines []string
	logf := func(format string, args ...any) { lines = append(lines, fmt.Sprintf(format, args...)) }

	func() {
		defer timed("checkout", logf)()
		if len(lines) != 0 {
			t.Fatal("timed logged before the function finished")
		}
	}()

	if len(lines) != 1 || !strings.HasPrefix(lines[0], "checkout took ") {
		t.Fatalf("lines = %q, want one line starting %q", lines, "checkout took ")
	}
}
