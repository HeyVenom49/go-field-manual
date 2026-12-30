package timeout

import (
	"testing"
	"time"
)

func TestWithTimeoutFast(t *testing.T) {
	v, ok := WithTimeout(func() int { return 7 }, 100*time.Millisecond)
	if !ok || v != 7 {
		t.Fatalf("got %d, %t; want 7, true", v, ok)
	}
}

func TestWithTimeoutSlow(t *testing.T) {
	start := time.Now()
	v, ok := WithTimeout(func() int {
		time.Sleep(150 * time.Millisecond)
		return 7
	}, 20*time.Millisecond)
	if ok || v != 0 {
		t.Fatalf("got %d, %t; want 0, false", v, ok)
	}
	if elapsed := time.Since(start); elapsed > 100*time.Millisecond {
		t.Fatalf("returned after %v; it should give up after about 20ms", elapsed)
	}
}
