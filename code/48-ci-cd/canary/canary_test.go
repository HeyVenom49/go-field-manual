package canary

import (
	"fmt"
	"testing"
)

func users(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("user-%d", i)
	}
	return out
}

func TestRolloutIsCloseToPercent(t *testing.T) {
	for _, pct := range []int{0, 5, 25, 50, 100} {
		t.Run(fmt.Sprintf("%d%%", pct), func(t *testing.T) {
			f := Flag{Name: "new-checkout", Percent: pct}
			on := 0
			for _, u := range users(10000) {
				if f.Enabled(u) {
					on++
				}
			}
			got := on * 100 / 10000
			if got < pct-2 || got > pct+2 {
				t.Fatalf("%d%% enabled, want about %d%%", got, pct)
			}
		})
	}
}

func TestSameUserSameAnswer(t *testing.T) {
	f := Flag{Name: "new-checkout", Percent: 30}
	for _, u := range users(500) {
		first := f.Enabled(u)
		for range 3 {
			if f.Enabled(u) != first {
				t.Fatalf("%s flipped", u)
			}
		}
	}
}

func TestRaisingPercentOnlyAddsUsers(t *testing.T) {
	low := Flag{Name: "new-checkout", Percent: 10}
	high := Flag{Name: "new-checkout", Percent: 50}
	for _, u := range users(5000) {
		if low.Enabled(u) && !high.Enabled(u) {
			t.Fatalf("%s lost the feature when the rollout grew", u)
		}
	}
}

func TestAllowAndDenyLists(t *testing.T) {
	f := Flag{Name: "new-checkout", Percent: 0, Allow: []string{"staff-1"}, Deny: []string{"tenant-broken"}}
	if !f.Enabled("staff-1") {
		t.Error("allow-listed user should be enabled at 0%")
	}
	f.Percent = 100
	if f.Enabled("tenant-broken") {
		t.Error("deny-listed user should be disabled at 100%")
	}
}

func TestFlagsPickDifferentUsers(t *testing.T) {
	a := Flag{Name: "new-checkout", Percent: 50}
	b := Flag{Name: "dark-mode", Percent: 50}
	same := 0
	for _, u := range users(2000) {
		if a.Enabled(u) == b.Enabled(u) {
			same++
		}
	}
	if same > 1200 { // independent flags agree about half the time
		t.Fatalf("flags agree for %d of 2000 users: not independent", same)
	}
}
