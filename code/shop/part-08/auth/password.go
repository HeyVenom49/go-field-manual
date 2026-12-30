// Package auth is accounts, passwords and login sessions.
package auth

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// Cost is bcrypt's work factor: each +1 doubles the time to hash. At 12 a
// hash takes about a quarter of a second, which a user never notices at
// login but makes guessing millions of passwords from a stolen database
// very slow. Tests may lower it; nothing else should.
var Cost = 12

// ErrBadPassword means a new password is too short or too long.
var ErrBadPassword = errors.New("password must be 10 to 72 bytes long")

// HashPassword returns a bcrypt hash of pw, with a random salt built in.
// Store the hash, never the password.
func HashPassword(pw string) (string, error) {
	if len(pw) < 10 || len(pw) > 72 { // long beats complex; bcrypt only reads 72 bytes
		return "", ErrBadPassword
	}
	h, err := bcrypt.GenerateFromPassword([]byte(pw), Cost)
	return string(h), err
}

// CheckPassword reports whether pw matches the hash. bcrypt compares in
// constant time, so the answer's timing gives nothing away.
func CheckPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}
