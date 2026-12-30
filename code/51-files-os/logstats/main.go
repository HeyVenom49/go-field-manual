// Streaming a log file line by line: memory stays flat no matter how big
// the file is, because only one line is held at a time. The "file" here is
// generated, so the example is self-contained; os.Open gives the same
// io.Reader for a real one.
package main

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

type stats struct {
	lines, bad int
	byStatus   map[int]int
	byPath     map[string]int
	bytes      int64
}

// scan reads access-log lines: METHOD PATH STATUS BYTES.
func scan(r io.Reader) (stats, error) {
	s := stats{byStatus: map[int]int{}, byPath: map[string]int{}}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024) // allow lines up to 1 MB
	for sc.Scan() {
		s.lines++
		f := strings.Fields(sc.Text())
		if len(f) != 4 {
			s.bad++
			continue
		}
		status, err1 := strconv.Atoi(f[2])
		n, err2 := strconv.ParseInt(f[3], 10, 64)
		if err1 != nil || err2 != nil {
			s.bad++
			continue
		}
		s.byStatus[status]++
		s.byPath[f[1]]++
		s.bytes += n
	}
	return s, sc.Err() // always check: a read error or too-long line ends Scan early
}

// generate writes n log lines into w (a pipe), from a goroutine, so the
// log is streamed and never held in memory as a whole.
func generate(w *io.PipeWriter, n int) {
	paths := []string{"/api/links", "/Abc2345", "/healthz", "/Def3456"}
	bw := bufio.NewWriter(w) // buffer small writes into big ones
	for i := range n {
		status := []int{200, 302, 302, 404, 201, 302}[i%6]
		if i%1000 == 999 {
			fmt.Fprintln(bw, "garbled line")
			continue
		}
		fmt.Fprintf(bw, "GET %s %d %d\n", paths[i%4], status, 100+i%400)
	}
	w.CloseWithError(bw.Flush())
}

func main() {
	pr, pw := io.Pipe()
	go generate(pw, 250_000)

	s, err := scan(pr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "scan:", err)
		os.Exit(1)
	}
	fmt.Printf("lines: %d (unparseable: %d), bytes served: %d\n", s.lines, s.bad, s.bytes)
	for _, st := range slices.Sorted(maps.Keys(s.byStatus)) {
		fmt.Printf("  status %d: %d\n", st, s.byStatus[st])
	}
	top := slices.SortedFunc(maps.Keys(s.byPath), func(a, b string) int {
		return cmp.Or(cmp.Compare(s.byPath[b], s.byPath[a]), cmp.Compare(a, b))
	})
	fmt.Println("top path:", top[0], s.byPath[top[0]])

	// What happens with a line longer than the scanner's buffer:
	long := strings.NewReader("ok\n" + strings.Repeat("x", 2*1024*1024) + "\nnever reached\n")
	_, err = scan(long)
	fmt.Println("2 MB line:", err)
}
