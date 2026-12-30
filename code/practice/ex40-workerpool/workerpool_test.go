package workerpool

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestWorkerPoolOrderAndConcurrency(t *testing.T) {
	jobs := make([]int, 200)
	for i := range jobs {
		jobs[i] = i
	}
	var running, peak, calls atomic.Int32
	f := func(n int) int {
		calls.Add(1)
		now := running.Add(1)
		for {
			old := peak.Load()
			if now <= old || peak.CompareAndSwap(old, now) {
				break
			}
		}
		// Uneven work, so jobs finish out of order.
		time.Sleep(time.Duration((n*37)%5) * 200 * time.Microsecond)
		running.Add(-1)
		return n * n
	}
	got := WorkerPool(jobs, 4, f)
	if len(got) != len(jobs) {
		t.Fatalf("got %d results, want %d", len(got), len(jobs))
	}
	for i, v := range got {
		if v != i*i {
			t.Fatalf("result %d = %d, want %d: results must be in input order", i, v, i*i)
		}
	}
	if calls.Load() != 200 {
		t.Fatalf("f was called %d times, want 200 (once per job)", calls.Load())
	}
	if p := peak.Load(); p < 2 || p > 4 {
		t.Fatalf("at most %d jobs ran at once; want between 2 and 4 with 4 workers", p)
	}
}

func TestWorkerPoolEdges(t *testing.T) {
	if got := WorkerPool(nil, 4, func(n int) int { return n }); len(got) != 0 {
		t.Fatalf("no jobs gave %v", got)
	}
	got := WorkerPool([]int{1, 2, 3}, 0, func(n int) int { return n * 10 })
	if len(got) != 3 || got[0] != 10 || got[2] != 30 {
		t.Fatalf("workers = 0 should mean one worker: got %v", got)
	}
}
