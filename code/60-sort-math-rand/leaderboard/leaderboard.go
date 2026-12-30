// Package leaderboard ranks players with a multi-key sort.
package leaderboard

import (
	"cmp"
	"slices"
)

// Player is one entry. JoinedAt is a sequence number: lower joined earlier.
type Player struct {
	Name     string
	Score    int
	JoinedAt int
}

// Rank returns the players ordered by score (highest first), then by who
// joined first, then by name. It doesn't modify ps.
func Rank(ps []Player) []Player {
	out := slices.Clone(ps) // sort a copy: callers keep their order
	if out == nil {
		out = []Player{} // Clone(nil) is nil; return an empty list instead
	}
	slices.SortFunc(out, func(a, b Player) int {
		return cmp.Or(
			cmp.Compare(b.Score, a.Score), // b before a: descending
			cmp.Compare(a.JoinedAt, b.JoinedAt),
			cmp.Compare(a.Name, b.Name),
		)
	})
	return out
}
