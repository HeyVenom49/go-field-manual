package sample

import (
	"math/rand/v2"
	"slices"
	"testing"
)

var letters = []string{"a", "b", "c", "d", "e", "f", "g", "h"}

func TestSampleNoRepeats(t *testing.T) {
	for seed := uint64(1); seed <= 50; seed++ {
		got := Sample(rand.New(rand.NewPCG(seed, 0)), letters, 5)
		if len(got) != 5 {
			t.Fatalf("seed %d: got %d items, want 5", seed, len(got))
		}
		seen := map[string]bool{}
		for _, s := range got {
			if seen[s] || !slices.Contains(letters, s) {
				t.Fatalf("seed %d: %q has a repeat or an unknown item", seed, got)
			}
			seen[s] = true
		}
	}
}

func TestSampleSameSeedSameResult(t *testing.T) {
	a := Sample(rand.New(rand.NewPCG(7, 7)), letters, 4)
	b := Sample(rand.New(rand.NewPCG(7, 7)), letters, 4)
	if !slices.Equal(a, b) {
		t.Fatalf("same seed gave %q and %q", a, b)
	}
}

func TestSampleIsRandom(t *testing.T) {
	first := Sample(rand.New(rand.NewPCG(1, 0)), letters, 3)
	for seed := uint64(2); seed <= 20; seed++ {
		if !slices.Equal(first, Sample(rand.New(rand.NewPCG(seed, 0)), letters, 3)) {
			return
		}
	}
	t.Fatal("20 different seeds all gave the same sample")
}

func TestSampleAllShuffled(t *testing.T) {
	shuffled := false
	for seed := uint64(1); seed <= 20; seed++ {
		got := Sample(rand.New(rand.NewPCG(seed, 0)), letters, 100)
		sorted := slices.Sorted(slices.Values(got))
		if !slices.Equal(sorted, letters) {
			t.Fatalf("k > len should return every item once, got %q", got)
		}
		if !slices.Equal(got, letters) {
			shuffled = true
		}
	}
	if !shuffled {
		t.Fatal("k > len should shuffle, but the order never changed")
	}
}

func TestSampleKeepsInputAndEdges(t *testing.T) {
	in := slices.Clone(letters)
	Sample(rand.New(rand.NewPCG(3, 3)), in, 8)
	if !slices.Equal(in, letters) {
		t.Fatalf("Sample modified its input: %q", in)
	}
	if got := Sample(rand.New(rand.NewPCG(1, 1)), letters, 0); len(got) != 0 {
		t.Fatalf("k = 0 gave %q", got)
	}
	if got := Sample(rand.New(rand.NewPCG(1, 1)), nil, 3); len(got) != 0 {
		t.Fatalf("empty input gave %q", got)
	}
}
