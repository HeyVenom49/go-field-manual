package counter

import "testing"

func TestCounter(t *testing.T) {
	inc, get := NewCounter()
	if got := get(); got != 0 {
		t.Fatalf("new counter: get() = %d, want 0", got)
	}
	if got := inc(); got != 1 {
		t.Fatalf("first inc() = %d, want 1", got)
	}
	inc()
	if got := inc(); got != 3 {
		t.Fatalf("third inc() = %d, want 3", got)
	}
	if got := get(); got != 3 {
		t.Fatalf("get() = %d, want 3", got)
	}
}

func TestCountersAreIndependent(t *testing.T) {
	incA, getA := NewCounter()
	incB, getB := NewCounter()
	incA()
	incA()
	incB()
	if getA() != 2 || getB() != 1 {
		t.Fatalf("counters share state: a=%d b=%d, want a=2 b=1", getA(), getB())
	}
}
