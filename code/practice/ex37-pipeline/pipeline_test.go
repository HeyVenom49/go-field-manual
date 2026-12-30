package pipeline

import (
	"slices"
	"testing"
	"time"
)

// collect reads the channel until it is closed, failing instead of hanging.
func collect(t *testing.T, ch <-chan int) []int {
	t.Helper()
	var got []int
	timeout := time.After(time.Second)
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				return got
			}
			got = append(got, v)
		case <-timeout:
			t.Fatalf("channel not closed after 1s; got %v so far", got)
		}
	}
}

func TestSquares(t *testing.T) {
	if got := collect(t, Squares([]int{1, 2, 3, -4})); !slices.Equal(got, []int{1, 4, 9, 16}) {
		t.Fatalf("got %v, want [1 4 9 16]", got)
	}
}

func TestSquaresEmpty(t *testing.T) {
	if got := collect(t, Squares(nil)); len(got) != 0 {
		t.Fatalf("got %v, want nothing", got)
	}
}

func TestSquaresMany(t *testing.T) {
	in := make([]int, 1000)
	want := make([]int, 1000)
	for i := range in {
		in[i], want[i] = i, i*i
	}
	if got := collect(t, Squares(in)); !slices.Equal(got, want) {
		t.Fatal("1000 squares came back wrong or out of order")
	}
}
