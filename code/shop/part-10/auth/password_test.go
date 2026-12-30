package auth

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashPassword(t *testing.T) {
	h, err := HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(h, "correct horse") {
		t.Fatal("the hash must not contain the password")
	}
	if c, _ := bcrypt.Cost([]byte(h)); c != 12 {
		t.Errorf("bcrypt cost = %d, want 12", c)
	}
	if !CheckPassword(h, "correct horse battery") || CheckPassword(h, "correct horse batterY") {
		t.Error("CheckPassword accepts only the right password")
	}
	h2, _ := HashPassword("correct horse battery")
	if h == h2 {
		t.Error("two hashes of one password should differ (random salt)")
	}
}

func TestHashPasswordRules(t *testing.T) {
	for _, pw := range []string{"", "short", "9 chars!!", strings.Repeat("x", 73)} {
		if _, err := HashPassword(pw); !errors.Is(err, ErrBadPassword) {
			t.Errorf("HashPassword(%d chars): err = %v, want ErrBadPassword", len(pw), err)
		}
	}
}

func TestTokens(t *testing.T) {
	tok, hash := NewToken()
	if len(tok) != 43 { // 32 bytes in base64url without padding
		t.Errorf("token %q has %d characters, want 43", tok, len(tok))
	}
	if string(HashToken(tok)) != string(hash) || len(hash) != 32 {
		t.Error("HashToken(token) must give the stored hash (SHA-256, 32 bytes)")
	}
	if tok2, _ := NewToken(); tok2 == tok {
		t.Error("tokens must be random")
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got, err := NormalizeEmail("  Asha@Example.COM "); err != nil || got != "asha@example.com" {
		t.Errorf("NormalizeEmail = %q, %v", got, err)
	}
	for _, bad := range []string{"", "asha", "@example.com", "asha@", "a b@example.com"} {
		if _, err := NormalizeEmail(bad); err == nil {
			t.Errorf("NormalizeEmail(%q): want an error", bad)
		}
	}
}
