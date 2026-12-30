// Consistent hashing: spread keys (short codes) across cache nodes so that
// adding or removing a node moves only ~1/N of the keys. With plain
// hash(key) % N, changing N moves almost every key, which empties the
// whole cache at once.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
)

type Ring struct {
	vnodes int               // virtual nodes per real node: smooths the spread
	hashes []uint32          // sorted positions on the ring
	owner  map[uint32]string // position → node
}

func NewRing(vnodes int, nodes ...string) *Ring {
	r := &Ring{vnodes: vnodes, owner: map[uint32]string{}}
	for _, n := range nodes {
		r.Add(n)
	}
	return r
}

// hash must spread similar inputs ("cache-a#1", "cache-a#2") evenly;
// the first 4 bytes of SHA-256 do. (FNV-32a clustered them badly here.)
func hash(s string) uint32 {
	sum := sha256.Sum256([]byte(s))
	return binary.BigEndian.Uint32(sum[:4])
}

func (r *Ring) Add(node string) {
	for i := range r.vnodes {
		h := hash(node + "#" + strconv.Itoa(i))
		r.owner[h] = node
		r.hashes = append(r.hashes, h)
	}
	slices.Sort(r.hashes)
}

// Get walks clockwise from the key's position to the first node position.
func (r *Ring) Get(key string) string {
	h := hash(key)
	i := sort.Search(len(r.hashes), func(i int) bool { return r.hashes[i] >= h })
	if i == len(r.hashes) {
		i = 0 // wrap around the ring
	}
	return r.owner[r.hashes[i]]
}

func keys(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("code-%06d", i)
	}
	return out
}

func spread(assign map[string]string) string {
	count := map[string]int{}
	for _, n := range assign {
		count[n]++
	}
	s := ""
	for _, n := range slices.Sorted(maps.Keys(count)) {
		s += fmt.Sprintf(" %s=%d", n, count[n])
	}
	return s
}

func main() {
	ks := keys(100_000)
	nodes := []string{"cache-a", "cache-b", "cache-c"}

	// Naive modulo placement.
	mod := func(n int) map[string]string {
		m := map[string]string{}
		all := []string{"cache-a", "cache-b", "cache-c", "cache-d"}
		for _, k := range ks {
			m[k] = all[hash(k)%uint32(n)]
		}
		return m
	}
	before, after := mod(3), mod(4)
	moved := 0
	for _, k := range ks {
		if before[k] != after[k] {
			moved++
		}
	}
	fmt.Printf("hash %% N, 3 → 4 nodes: %d of %d keys moved (%.0f%%)\n", moved, len(ks), 100*float64(moved)/float64(len(ks)))

	// Consistent hashing, with and without virtual nodes.
	for _, v := range []int{1, 150} {
		r := NewRing(v, nodes...)
		b := map[string]string{}
		for _, k := range ks {
			b[k] = r.Get(k)
		}
		r.Add("cache-d")
		a := map[string]string{}
		moved, wrong := 0, 0
		for _, k := range ks {
			a[k] = r.Get(k)
			if a[k] != b[k] {
				moved++
				if a[k] != "cache-d" {
					wrong++ // keys should only ever move TO the new node
				}
			}
		}
		fmt.Printf("\nring with %d vnode(s) per node:\n", v)
		fmt.Printf("  before:%s\n", spread(b))
		fmt.Printf("  after: %s\n", spread(a))
		fmt.Printf("  moved: %d keys (%.0f%%), all to cache-d: %v\n", moved, 100*float64(moved)/float64(len(ks)), wrong == 0)
	}
}
