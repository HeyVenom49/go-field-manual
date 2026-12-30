package allocs

import (
	"strings"
	"testing"
)

var parts = []string{"alpha", "beta", "gamma", "delta", "epsilon", "zeta", "eta", "theta"}

var sinkS string
var sinkI []int
var sinkP *Point
var sinkV Point
var sinkM map[string]int

var words = func() []string {
	w := make([]string, 500)
	for i := range w {
		w[i] = strings.Repeat("x", i%7+1) + string(rune('a'+i%26))
	}
	return w
}()

// testing.AllocsPerRun counts heap allocations per call: unlike timings,
// it's deterministic, so it makes a stable regression test.
func TestAllocations(t *testing.T) {
	tests := []struct {
		name    string
		fn      func()
		atMost  float64
		atLeast float64
	}{
		{"JoinNaive", func() { sinkS = JoinNaive(parts) }, 100, 5},
		{"JoinBuilder", func() { sinkS = JoinBuilder(parts) }, 1, 0},
		{"SquaresAppend", func() { sinkI = SquaresAppend(1000) }, 100, 5},
		{"SquaresPrealloc", func() { sinkI = SquaresPrealloc(1000) }, 1, 1},
		{"CountNoHint", func() { sinkM = CountNoHint(words) }, 100, 5},
		{"CountHint", func() { sinkM = CountHint(words) }, 4, 1},
		{"NewPoint (escapes)", func() { sinkP = NewPoint(1, 2) }, 1, 1},
		{"MakePoint (stack)", func() { sinkV = MakePoint(1, 2) }, 0, 0},
	}
	for _, tt := range tests {
		got := testing.AllocsPerRun(100, tt.fn)
		t.Logf("%-20s %2.0f allocs/op", tt.name, got)
		if got > tt.atMost || got < tt.atLeast {
			t.Errorf("%s: %v allocs/op, want between %v and %v", tt.name, got, tt.atLeast, tt.atMost)
		}
	}
}

func TestSameResults(t *testing.T) {
	if JoinNaive(parts) != JoinBuilder(parts) {
		t.Error("joins differ")
	}
	if len(CountNoHint(words)) != len(CountHint(words)) {
		t.Error("counts differ")
	}
	a, b := SquaresAppend(50), SquaresPrealloc(50)
	for i := range a {
		if a[i] != b[i] {
			t.Fatal("squares differ")
		}
	}
}

// Benchmarks for timings (run with: go test -bench . -benchmem).
func BenchmarkJoinNaive(b *testing.B) {
	for b.Loop() {
		sinkS = JoinNaive(parts)
	}
}

func BenchmarkJoinBuilder(b *testing.B) {
	for b.Loop() {
		sinkS = JoinBuilder(parts)
	}
}

func BenchmarkSquaresAppend(b *testing.B) {
	for b.Loop() {
		sinkI = SquaresAppend(1000)
	}
}

func BenchmarkSquaresPrealloc(b *testing.B) {
	for b.Loop() {
		sinkI = SquaresPrealloc(1000)
	}
}
