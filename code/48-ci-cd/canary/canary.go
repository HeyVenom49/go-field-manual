// Package canary decides who gets a new feature or release: a stable,
// deterministic percentage rollout. The same user always lands in the same
// bucket, so their experience doesn't flip between requests, and raising
// the percentage only ever adds users.
package canary

import (
	"hash/fnv"
	"slices"
)

// Flag is a feature rolled out to a percentage of users, plus explicit
// allow and deny lists (staff first, a broken tenant out).
type Flag struct {
	Name    string
	Percent int // 0–100
	Allow   []string
	Deny    []string
}

// bucket maps a user to 0–99, mixing in the flag name so different flags
// pick different users.
func bucket(flag, user string) int {
	h := fnv.New32a()
	h.Write([]byte(flag))
	h.Write([]byte{0})
	h.Write([]byte(user))
	return int(h.Sum32() % 100)
}

// Enabled reports whether user gets the flag.
func (f Flag) Enabled(user string) bool {
	switch {
	case slices.Contains(f.Deny, user):
		return false
	case slices.Contains(f.Allow, user):
		return true
	}
	return bucket(f.Name, user) < f.Percent
}
