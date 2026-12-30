// Password hashing with bcrypt and argon2id from golang.org/x/crypto.
package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
)

// --- bcrypt: salt and cost are stored inside the hash string ---

func bcryptDemo() {
	hash, err := bcrypt.GenerateFromPassword([]byte("s3cret-Pa55"), 12) // cost 12 ≈ 2^12 rounds
	if err != nil {
		panic(err)
	}
	fmt.Println("bcrypt hash prefix:", string(hash[:7]), "(algorithm $2a$, cost 12), length", len(hash))
	fmt.Println("  correct password:", bcrypt.CompareHashAndPassword(hash, []byte("s3cret-Pa55")) == nil)
	err = bcrypt.CompareHashAndPassword(hash, []byte("guess"))
	fmt.Println("  wrong password:  ", errors.Is(err, bcrypt.ErrMismatchedHashAndPassword))

	// Each +1 of cost doubles the work: tune it so one hash takes ~100–300ms.
	t10 := timeIt(func() { bcrypt.GenerateFromPassword([]byte("x"), 10) })
	t12 := timeIt(func() { bcrypt.GenerateFromPassword([]byte("x"), 12) })
	fmt.Println("  cost 12 takes over 2× cost 10:", t12 > 2*t10)

	_, err = bcrypt.GenerateFromPassword([]byte(strings.Repeat("a", 73)), 10)
	fmt.Println("  73-byte password:", err) // bcrypt only uses 72 bytes, and x/crypto refuses more
}

// --- argon2id: you store the parameters and salt yourself (PHC string format) ---

type params struct {
	time, memory uint32
	threads      uint8
	keyLen       uint32
}

var p = params{time: 1, memory: 64 * 1024, threads: 4, keyLen: 32} // 64 MiB

func argonHash(password string) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	key := argon2.IDKey([]byte(password), salt, p.time, p.memory, p.threads, p.keyLen)
	enc := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.memory, p.time, p.threads, enc.EncodeToString(salt), enc.EncodeToString(key))
}

func argonVerify(password, encoded string) bool {
	parts := strings.Split(encoded, "$") // ["", "argon2id", "v=19", "m=…", salt, key]
	if len(parts) != 6 {
		return false
	}
	var q params
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &q.memory, &q.time, &q.threads); err != nil {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[4])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[5])
	if err1 != nil || err2 != nil {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, q.time, q.memory, q.threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

func argonDemo() {
	h := argonHash("s3cret-Pa55")
	parts := strings.Split(h, "$")
	fmt.Println("argon2id:", strings.Join(parts[:4], "$")+"$<salt>$<hash>")
	fmt.Println("  correct password:", argonVerify("s3cret-Pa55", h))
	fmt.Println("  wrong password:  ", argonVerify("guess", h))
	fmt.Println("  same password hashed twice is different (random salt):", argonHash("x") != argonHash("x"))
}

func timeIt(f func()) time.Duration {
	start := time.Now()
	f()
	return time.Since(start)
}

func main() {
	bcryptDemo()
	argonDemo()
}
