// math/rand/v2 (Go 1.22+) for simulations, sampling and jitter; crypto/rand
// for anything secret. Seeded generators give the same sequence every run.
package main

import (
	crand "crypto/rand"
	"fmt"
	"math/rand/v2"
	"strings"
)

func main() {
	// A seeded generator: same seed, same numbers. Good for tests and demos.
	r := rand.New(rand.NewPCG(1, 2))
	fmt.Println(r.IntN(100), r.IntN(100), r.IntN(100)) // [0, 100)
	fmt.Printf("%.4f\n", r.Float64())                  // [0.0, 1.0)

	r2 := rand.New(rand.NewPCG(1, 2))
	fmt.Println(r2.IntN(100), "<- same seed, same first number")

	// Dice, shuffles and picks.
	dice := make([]int, 10)
	for i := range dice {
		dice[i] = r.IntN(6) + 1 // 1..6
	}
	fmt.Println(dice)
	deck := []string{"A", "K", "Q", "J", "10"}
	r.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	fmt.Println(deck, deck[r.IntN(len(deck))])
	fmt.Println(r.Perm(5)) // a random permutation of 0..4

	// The top-level functions (rand.IntN, rand.N) use a random seed:
	// different every run, and safe from many goroutines. Fine for jitter:
	//   time.Sleep(rand.N(100 * time.Millisecond))

	// Secrets (tokens, passwords, keys) must come from crypto/rand.
	token := crand.Text() // Go 1.24+: 26 base32 characters, about 128 bits
	fmt.Println("token length:", len(token), "| alphabet ok:", strings.Trim(token, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") == "")
}
