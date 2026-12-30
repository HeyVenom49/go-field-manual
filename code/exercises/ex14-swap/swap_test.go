package swap

import "testing"

func TestSwap(t *testing.T) {
	a, b := 1, 2
	Swap(&a, &b)
	if a != 2 || b != 1 {
		t.Fatalf("after Swap: a=%d b=%d, want a=2 b=1", a, b)
	}
}

func TestSwapSameVariable(t *testing.T) {
	a := 5
	Swap(&a, &a)
	if a != 5 {
		t.Fatalf("Swap(&a, &a) changed a to %d", a)
	}
}
