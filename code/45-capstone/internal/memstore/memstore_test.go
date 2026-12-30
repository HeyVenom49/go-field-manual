package memstore

import (
	"sync"
	"testing"

	"goguide/45-capstone/link"
)

func TestConcurrentHits(t *testing.T) {
	s := New()
	s.Create(t.Context(), link.Link{Code: "x", URL: "https://example.com"})
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { s.IncrementHits(t.Context(), "x") })
	}
	wg.Wait()
	if l, _ := s.Get(t.Context(), "x"); l.Hits != 100 {
		t.Fatalf("hits = %d, want 100", l.Hits)
	}
}
