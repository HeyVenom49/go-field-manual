package patterns

import "container/heap"

// TopKFrequent returns the k most frequent words, most frequent first,
// ties broken alphabetically.
// Pattern: count with a map, keep a min-heap of size k (the weakest of the
// current top k on top, so it's cheap to evict). O(n log k).
func TopKFrequent(words []string, k int) []string {
	count := map[string]int{}
	for _, w := range words {
		count[w]++
	}
	h := &wordHeap{count: count}
	for w := range count {
		heap.Push(h, w)
		if h.Len() > k {
			heap.Pop(h) // drop the weakest
		}
	}
	out := make([]string, h.Len())
	for i := len(out) - 1; i >= 0; i-- { // pop weakest first, fill from the back
		out[i] = heap.Pop(h).(string)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// wordHeap implements heap.Interface: a min-heap by (count, then reverse
// alphabetical), so the "weakest" word is at index 0.
type wordHeap struct {
	words []string
	count map[string]int
}

func (h wordHeap) Len() int { return len(h.words) }
func (h wordHeap) Less(i, j int) bool {
	a, b := h.words[i], h.words[j]
	if h.count[a] != h.count[b] {
		return h.count[a] < h.count[b]
	}
	return a > b
}
func (h wordHeap) Swap(i, j int) { h.words[i], h.words[j] = h.words[j], h.words[i] }
func (h *wordHeap) Push(x any)   { h.words = append(h.words, x.(string)) }
func (h *wordHeap) Pop() any {
	last := h.words[len(h.words)-1]
	h.words = h.words[:len(h.words)-1]
	return last
}
