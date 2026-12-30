// Tokens, randomness and comparisons. math/rand is predictable; tokens
// must come from crypto/rand. Comparing secrets with == leaks timing;
// use crypto/subtle.
package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	mrand "math/rand/v2"
)

func main() {
	// VULNERABLE: a seeded math/rand generator is fully predictable.
	a := mrand.New(mrand.NewPCG(42, 0))
	b := mrand.New(mrand.NewPCG(42, 0)) // an attacker who guesses the seed
	fmt.Println("math/rand tokens equal?", a.Uint64() == b.Uint64())

	// Fix: crypto/rand. rand.Text (Go 1.24) gives a 26-char base32 token.
	tok := rand.Text()
	fmt.Println("crypto/rand token length:", len(tok))

	// Webhook signature check: HMAC-SHA256 of the body with a shared secret.
	secret := []byte("whsec_demo")
	body := []byte(`{"event":"payment.succeeded","order":"A1"}`)
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	expected := mac.Sum(nil)
	got, _ := hex.DecodeString(hex.EncodeToString(expected)) // header value from the sender

	// VULNERABLE: string(got) == string(expected) can return early on the first
	// differing byte, and that timing difference is measurable.
	fmt.Println("hmac.Equal:", hmac.Equal(got, expected))
	got[0] ^= 1
	fmt.Println("tampered:  ", hmac.Equal(got, expected))
	fmt.Println("subtle.ConstantTimeCompare(api keys):", subtle.ConstantTimeCompare([]byte("key-123"), []byte("key-124")))
}
