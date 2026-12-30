package emails

import (
	"slices"
	"testing"
)

func TestExtractEmails(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"Mail a@b.in or Ops@Shop.com; again a@b.in.", []string{"a@b.in", "Ops@Shop.com"}},
		{"<asha.k+orders@mail.example.co.in>, ravi_99@x.io", []string{"asha.k+orders@mail.example.co.in", "ravi_99@x.io"}},
		{"not an email: a@b, @x.com, user@", nil},
	}
	for _, tc := range cases {
		got := ExtractEmails(tc.in)
		if !slices.Equal(got, tc.want) {
			t.Errorf("ExtractEmails(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
