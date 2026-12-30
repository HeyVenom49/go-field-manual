package chunk

import (
	"reflect"
	"testing"
)

func TestChunk(t *testing.T) {
	cases := []struct {
		in   []int
		size int
		want [][]int
	}{
		{[]int{1, 2, 3, 4, 5, 6, 7}, 3, [][]int{{1, 2, 3}, {4, 5, 6}, {7}}},
		{[]int{1, 2, 3, 4}, 2, [][]int{{1, 2}, {3, 4}}},
		{[]int{1, 2}, 5, [][]int{{1, 2}}},
		{[]int{1, 2}, 0, nil},
		{[]int{1, 2}, -1, nil},
		{nil, 3, nil},
	}
	for _, tc := range cases {
		if got := Chunk(tc.in, tc.size); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("Chunk(%v, %d) = %v, want %v", tc.in, tc.size, got, tc.want)
		}
	}
}

// Appending to one chunk must not overwrite the next chunk or the input.
func TestChunksDoNotShareCapacity(t *testing.T) {
	in := []int{1, 2, 3, 4, 5, 6}
	chunks := Chunk(in, 3)
	chunks[0] = append(chunks[0], 99)
	if chunks[1][0] != 4 {
		t.Fatalf("appending to chunk 0 changed chunk 1: %v", chunks[1])
	}
	if in[3] != 4 {
		t.Fatalf("appending to chunk 0 changed the input: %v", in)
	}
}
