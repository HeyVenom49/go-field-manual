// Iterators compose: generic Filter and Map adapters build a lazy pipeline.
package main

import (
	"fmt"
	"iter"
	"slices"
	"strings"
)

func Filter[V any](seq iter.Seq[V], keep func(V) bool) iter.Seq[V] {
	return func(yield func(V) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

func Map[V, W any](seq iter.Seq[V], f func(V) W) iter.Seq[W] {
	return func(yield func(W) bool) {
		for v := range seq {
			if !yield(f(v)) {
				return
			}
		}
	}
}

// Take stops after n values: the upstream iterators stop too.
func Take[V any](seq iter.Seq[V], n int) iter.Seq[V] {
	return func(yield func(V) bool) {
		if n <= 0 {
			return
		}
		count := 0
		for v := range seq {
			if !yield(v) {
				return
			}
			count++
			if count == n {
				return
			}
		}
	}
}

func main() {
	emails := []string{"asha@x.io", "bot@spam.biz", "ravi@x.io", "meera@x.io", "dev@x.io"}

	seen := 0
	src := func(yield func(string) bool) { // a hand-written Seq that counts reads
		for _, e := range emails {
			seen++
			if !yield(e) {
				return
			}
		}
	}

	pipeline := Take(Map(Filter(src, func(e string) bool {
		return strings.HasSuffix(e, "@x.io")
	}), strings.ToUpper), 2)

	fmt.Println(slices.Collect(pipeline))
	fmt.Println("elements read from source:", seen, "of", len(emails))
}
