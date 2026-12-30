// A minimal HS256 JWT, built from the standard library so every step is
// visible. Production code uses a maintained library (e.g. golang-jwt/jwt),
// but must apply the same rules: pin the algorithm, check expiry, check
// signatures in constant time.
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Claims struct {
	Sub  string `json:"sub"`  // subject: the user ID
	Role string `json:"role"` // a custom claim
	Exp  int64  `json:"exp"`  // expiry, Unix seconds
	Iat  int64  `json:"iat"`  // issued at
}

var b64 = base64.RawURLEncoding

func sign(c Claims, key []byte) string {
	header := b64.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload, _ := json.Marshal(c)
	unsigned := header + "." + b64.EncodeToString(payload)
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(unsigned))
	return unsigned + "." + b64.EncodeToString(mac.Sum(nil))
}

var (
	ErrMalformed = errors.New("malformed token")
	ErrAlg       = errors.New("unexpected signing algorithm")
	ErrSignature = errors.New("invalid signature")
	ErrExpired   = errors.New("token expired")
)

func verify(token string, key []byte, now time.Time) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, ErrMalformed
	}
	hb, err := b64.DecodeString(parts[0])
	if err != nil {
		return Claims{}, ErrMalformed
	}
	var h struct{ Alg string }
	if json.Unmarshal(hb, &h) != nil || h.Alg != "HS256" { // pin the algorithm: never trust the header's choice
		return Claims{}, ErrAlg
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	sig, err := b64.DecodeString(parts[2])
	if err != nil || !hmac.Equal(sig, mac.Sum(nil)) { // constant-time comparison
		return Claims{}, ErrSignature
	}
	var c Claims
	pb, _ := b64.DecodeString(parts[1])
	if err := json.Unmarshal(pb, &c); err != nil {
		return Claims{}, ErrMalformed
	}
	if now.Unix() >= c.Exp {
		return Claims{}, ErrExpired
	}
	return c, nil
}

func main() {
	key := []byte("demo-secret-use-32+-random-bytes-from-a-secret-store")
	issued := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC) // fixed so the output is stable
	tok := sign(Claims{Sub: "u_42", Role: "admin", Iat: issued.Unix(), Exp: issued.Add(15 * time.Minute).Unix()}, key)

	parts := strings.Split(tok, ".")
	payload, _ := b64.DecodeString(parts[1])
	fmt.Printf("token:    %s.\n          %s.\n          %s\n", parts[0], parts[1], parts[2])
	fmt.Println("payload:", string(payload), "(base64, NOT encrypted: anyone can read it)")

	c, err := verify(tok, key, issued.Add(5*time.Minute))
	fmt.Printf("valid:    sub=%s role=%s err=%v\n", c.Sub, c.Role, err)

	_, err = verify(tok, key, issued.Add(20*time.Minute))
	fmt.Println("later:   ", err)

	// An attacker edits the payload to escalate privileges…
	forged, _ := json.Marshal(Claims{Sub: "u_7", Role: "admin", Exp: issued.Add(time.Hour).Unix()})
	tampered := parts[0] + "." + b64.EncodeToString(forged) + "." + parts[2]
	_, err = verify(tampered, key, issued)
	fmt.Println("tampered:", err)

	// …or claims there is no signature at all (the classic "alg":"none" attack).
	none := b64.EncodeToString([]byte(`{"alg":"none"}`)) + "." + b64.EncodeToString(forged) + "."
	_, err = verify(none, key, issued)
	fmt.Println("alg=none:", err)
}
