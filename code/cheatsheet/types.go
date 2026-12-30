package cheatsheet

import (
	"cmp"
	"fmt"
	"iter"
	"sync"
)

type User struct {
	ID    int
	Name  string
	email string // unexported: package-private
}

func (u User) Greeting() string { return "Hi, " + u.Name } // value receiver: reads
func (u *User) Rename(n string) { u.Name = n }             // pointer receiver: modifies

type Shape interface {
	Area() float64
}

type Rect struct{ W, H float64 }

func (r Rect) Area() float64 { return r.W * r.H } // Rect satisfies Shape implicitly

type Logger struct{ prefix string }

func (l Logger) Log(msg string) { fmt.Println(l.prefix + msg) }

type Service struct {
	Logger // embedded: Service gets Log()
	name   string
}

func Map[T, U any](s []T, f func(T) U) []U {
	out := make([]U, 0, len(s))
	for _, v := range s {
		out = append(out, f(v))
	}
	return out
}

func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func Countdown(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := n; i > 0; i-- {
			if !yield(i) {
				return
			}
		}
	}
}

type NotFoundError struct{ Key string }

func (e *NotFoundError) Error() string { return e.Key + " not found" }

type SafeCounter struct {
	mu sync.Mutex
	n  map[string]int
}

func (c *SafeCounter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n[key]++
}

func find(ok bool) error {
	var e *NotFoundError
	if !ok {
		e = &NotFoundError{Key: "x"}
	}
	return e // BUG: a nil *NotFoundError is a non-nil error; return nil instead
}
