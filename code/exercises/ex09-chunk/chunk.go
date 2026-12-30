// Package chunk is exercise 09.
package chunk

// Chunk splits s into consecutive pieces of size elements; the last piece may
// be shorter. size <= 0 or an empty s gives nil. Appending to one piece never
// overwrites another piece or s.
func Chunk(s []int, size int) [][]int {
	if size <= 0 || len(s) == 0 {
		return nil
	}
	var out [][]int
	for start := 0; start < len(s); start += size {
		end := min(start+size, len(s))
		// The full slice expression s[low:high:max] caps the capacity at the
		// chunk's end, so append must allocate instead of writing into s.
		out = append(out, s[start:end:end])
	}
	return out
}
