package grade

import "testing"

func TestGrade(t *testing.T) {
	cases := []struct {
		score int
		want  string
		ok    bool
	}{
		{100, "A", true}, {90, "A", true}, {89, "B", true}, {80, "B", true},
		{79, "C", true}, {70, "C", true}, {69, "D", true}, {60, "D", true},
		{59, "F", true}, {0, "F", true},
		{-1, "", false}, {101, "", false},
	}
	for _, tc := range cases {
		got, ok := Grade(tc.score)
		if got != tc.want || ok != tc.ok {
			t.Errorf("Grade(%d) = %q, %t; want %q, %t", tc.score, got, ok, tc.want, tc.ok)
		}
	}
}
