package safecounter

import (
	"sync"
	"testing"
)

func TestSafeCounter(t *testing.T) {
	var c SafeCounter // the zero value must be ready to use
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			for range 100 {
				c.Inc("hits")
			}
			if i%2 == 0 {
				c.Inc("even")
			}
			c.Value("hits") // reads race with writes too
		})
	}
	wg.Wait()
	if got := c.Value("hits"); got != 10_000 {
		t.Fatalf("Value(\"hits\") = %d, want 10000", got)
	}
	if got := c.Value("even"); got != 50 {
		t.Fatalf("Value(\"even\") = %d, want 50", got)
	}
	if got := c.Value("missing"); got != 0 {
		t.Fatalf("Value(\"missing\") = %d, want 0", got)
	}
}
