package anagrams

import (
	"reflect"
	"testing"
)

func TestGroupAnagrams(t *testing.T) {
	cases := []struct {
		in   []string
		want [][]string
	}{
		{
			[]string{"eat", "tea", "tan", "ate", "nat", "bat"},
			[][]string{{"ate", "eat", "tea"}, {"bat"}, {"nat", "tan"}},
		},
		{[]string{"listen", "silent", "enlist", "google"}, [][]string{{"enlist", "listen", "silent"}, {"google"}}},
		{[]string{"a", "a"}, [][]string{{"a", "a"}}},
		{[]string{"x"}, [][]string{{"x"}}},
	}
	for _, tc := range cases {
		if got := GroupAnagrams(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("GroupAnagrams(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestGroupAnagramsEmpty(t *testing.T) {
	if got := GroupAnagrams(nil); len(got) != 0 {
		t.Fatalf("GroupAnagrams(nil) = %q, want no groups", got)
	}
}
