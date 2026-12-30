// Password hashing with the standard library's crypto/pbkdf2 (Go 1.24+), and
// why comparisons must be constant-time. bcrypt or argon2id (next example,
// in x/crypto) are better choices for new systems; PBKDF2 is the one to use
// when a standard (e.g. FIPS) requires it.
package main

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
)

const iterations = 600_000 // OWASP's 2023 guidance for PBKDF2-HMAC-SHA256

func hash(password string, salt []byte) []byte {
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, 32)
	if err != nil {
		panic(err)
	}
	return key
}

func main() {
	// Real code: salt := make([]byte, 16); rand.Read(salt), stored next to the hash.
	salt := []byte("fixed-demo-salt!")
	stored := hash("correct horse battery staple", salt)
	fmt.Println("stored hash:", hex.EncodeToString(stored)[:32]+"…")

	for _, attempt := range []string{"correct horse battery staple", "Correct horse battery staple"} {
		ok := subtle.ConstantTimeCompare(hash(attempt, salt), stored) == 1 // not bytes.Equal
		fmt.Printf("login with %q → %v\n", attempt, ok)
	}

	// Same password, different salt → completely different hash, so identical
	// passwords don't look identical in a leaked database.
	other := hash("correct horse battery staple", []byte("another-salt-123"))
	fmt.Println("same password, other salt:", hex.EncodeToString(other)[:32]+"…")
}
