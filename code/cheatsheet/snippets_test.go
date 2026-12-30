package cheatsheet

import (
	"bufio"
	"container/heap"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"
)

var _ = []any{exec.Command, routes, createUser, withLogging, userName, serve, logger}

func TestBasics(t *testing.T) {
	var count int        // zero value: 0
	name := "gopher"     // type inferred: string
	const MaxRetries = 3 // untyped constant
	x, y := 1, 2
	x, y = y, x // swap

	f := float64(count) / 2 // explicit conversions only
	n, err := strconv.Atoi("42")
	s := strconv.Itoa(n)

	if f != 0 || name != "gopher" || x != 2 || y != 1 || err != nil || s != "42" || MaxRetries != 3 {
		t.Fatal("basics")
	}

	sum := 0
	for i := range 3 { // 0, 1, 2
		sum += i
	}
	for sum < 10 { // a while loop
		sum++
	}
	switch {
	case sum > 5:
		sum = 5
	default:
		sum = 0
	}
	if v, ok := os.LookupEnv("PORT"); ok { // v and ok exist only in the if
		fmt.Println("port", v)
	}
	if sum != 5 {
		t.Fatal(sum)
	}
}

func divmod(a, b int) (q, r int) { return a / b, a % b }

func total(nums ...int) int {
	t := 0
	for _, n := range nums {
		t += n
	}
	return t
}

func counter() func() int {
	c := 0
	return func() int { c++; return c }
}

func TestFunctions(t *testing.T) {
	q, r := divmod(7, 2)
	next := counter()
	next()
	if q != 3 || r != 1 || total(1, 2, 3) != 6 || total([]int{4, 5}...) != 9 || next() != 2 {
		t.Fatal("functions")
	}
}

func TestDefer(t *testing.T) {
	b, err := readConfig("doc.go")
	if err != nil || !strings.HasPrefix(string(b), "// Package cheatsheet") {
		t.Fatalf("readConfig: %v", err)
	}
}

func TestTypedNil(t *testing.T) {
	if find(true) == nil {
		t.Fatal("expected the typed-nil trap to produce a non-nil error")
	}
}

func TestSlicesMaps(t *testing.T) {
	nums := make([]int, 0, 10) // len 0, cap 10
	nums = append(nums, 3, 1, 2)
	part := nums[1:3] // shares the array
	dup := slices.Clone(nums)
	slices.Sort(dup)
	i := slices.Index(nums, 2)
	if len(part) != 2 || !slices.Equal(dup, []int{1, 2, 3}) || i != 2 || !slices.Contains(nums, 3) {
		t.Fatal("slices")
	}

	ages := map[string]int{"asha": 31}
	ages["ravi"] = 28
	age, ok := ages["zoe"] // 0, false
	delete(ages, "ravi")
	for _, k := range slices.Sorted(maps.Keys(ages)) {
		fmt.Println(k, ages[k])
	}
	if age != 0 || ok || len(ages) != 1 {
		t.Fatal("maps")
	}
}

func TestStringsPointers(t *testing.T) {
	s := "héllo"
	fmt.Println(len(s), utf8.RuneCountInString(s)) // 6 bytes, 5 runes
	for i, r := range s {
		_, _ = i, r // byte offset, rune
	}
	var b strings.Builder
	b.WriteString("go")
	b.WriteByte('!')
	parts := strings.Split("a,b,c", ",")
	up := strings.ToUpper(strings.TrimSpace("  hi "))

	n := 1
	p := &n // p points to n
	*p = 2  // n is now 2
	q := new(int)

	if b.String() != "go!" || len(parts) != 3 || up != "HI" || n != 2 || *q != 0 {
		t.Fatal("strings/pointers")
	}
}

func TestTypes(t *testing.T) {
	u := User{ID: 1, Name: "Asha"}
	u.Rename("Asha K")
	var sh Shape = Rect{W: 2, H: 3}
	if r, ok := sh.(Rect); ok { // type assertion
		_ = r.W
	}
	switch v := sh.(type) { // type switch
	case Rect:
		_ = v.H
	}
	svc := Service{Logger: Logger{prefix: "[svc] "}, name: "api"}
	svc.Log("started")

	lens := Map([]string{"go", "rust"}, func(s string) int { return len(s) })
	for n := range Countdown(3) { // 3, 2, 1
		_ = n
	}
	if u.Greeting() != "Hi, Asha K" || sh.Area() != 6 || !slices.Equal(lens, []int{2, 4}) || Max(3, 7) != 7 {
		t.Fatal("types")
	}
}

var ErrEmpty = errors.New("empty input")

func TestErrors(t *testing.T) {
	err := fmt.Errorf("load config: %w", ErrEmpty) // wrap with context
	if errors.Is(err, ErrEmpty) {                  // matches through wrapping
		t.Log("empty")
	}
	var nf *NotFoundError
	err = fmt.Errorf("get: %w", &NotFoundError{Key: "user"})
	if errors.As(err, &nf) { // extract a typed error
		t.Log(nf.Key)
	}
	joined := errors.Join(ErrEmpty, io.EOF)

	safe := func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("recovered: %v", r)
			}
		}()
		panic("boom")
	}
	if !errors.Is(joined, io.EOF) || nf.Key != "user" || safe() == nil {
		t.Fatal("errors")
	}
}

func TestConcurrency(t *testing.T) {
	var wg sync.WaitGroup
	results := make(chan int, 3)
	for i := range 3 {
		wg.Go(func() { results <- i * i }) // Go 1.25
	}
	wg.Wait()
	close(results)
	sum := 0
	for r := range results { // until closed and drained
		sum += r
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	select {
	case v := <-make(chan int):
		_ = v
	case <-ctx.Done():
		t.Log(ctx.Err()) // context deadline exceeded
	}

	var hits atomic.Int64
	hits.Add(1)
	c := SafeCounter{n: map[string]int{}}
	c.Inc("a")

	sem := make(chan struct{}, 4) // at most 4 at a time
	for range 10 {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			// do bounded work
		})
	}
	wg.Wait()
	if sum != 5 || hits.Load() != 1 || c.n["a"] != 1 {
		t.Fatal("concurrency")
	}
}

func TestRuntime(t *testing.T) {
	fmt.Println(runtime.GOMAXPROCS(0), runtime.NumGoroutine())
	debug.SetMemoryLimit(512 << 20) // like GOMEMLIMIT=512MiB
	if info, ok := debug.ReadBuildInfo(); ok {
		fmt.Println(info.GoVersion, info.Main.Path)
	}
}

func Add(a, b int) int { return a + b }

func TestAdd(t *testing.T) {
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{"positive", 2, 3, 5},
		{"negative", -2, -3, -5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Add(tt.a, tt.b); got != tt.want {
				t.Errorf("Add(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func BenchmarkAdd(b *testing.B) {
	for b.Loop() { // Go 1.24
		Add(2, 3)
	}
}

func TestHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/users/42", nil)
	rec := httptest.NewRecorder()
	routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"42"`) {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
}

func TestTools(t *testing.T) {
	fs := flag.NewFlagSet("tool", flag.ContinueOnError)
	limit := fs.Int("limit", 10, "max rows")
	fs.Parse([]string{"-limit", "5", "out.csv"})
	fmt.Println(*limit, fs.Args()) // 5 [out.csv]

	sc := bufio.NewScanner(strings.NewReader("a\nb\n"))
	lines := 0
	for sc.Scan() {
		lines++ // sc.Text() is the current line
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}

	out, err := exec.CommandContext(context.Background(), "go", "version").Output()
	if err != nil || !strings.HasPrefix(string(out), "go version") || *limit != 5 || lines != 2 {
		t.Fatal("tools")
	}
}

func TestInterviewIdioms(t *testing.T) {
	var stack []int
	stack = append(stack, 1, 2)  // push
	top := stack[len(stack)-1]   // peek
	stack = stack[:len(stack)-1] // pop
	queue := []int{1, 2}
	head, queue := queue[0], queue[1:] // dequeue
	seen := map[string]struct{}{}
	seen["go"] = struct{}{}
	_, ok := seen["go"]

	h := &IntHeap{5, 1, 3}
	heap.Init(h)
	heap.Push(h, 0)
	smallest := heap.Pop(h).(int)

	if top != 2 || len(stack) != 1 || head != 1 || len(queue) != 1 || !ok || smallest != 0 {
		t.Fatal("idioms")
	}
}

type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] } // min-heap
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *IntHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *IntHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}
