package slug

import "testing"

var cases = []struct{ in, want string }{
	{"Blue Shirt (XL)!", "blue-shirt-xl"},
	{"  Go  Programming  ", "go-programming"},
	{"iPhone 17 Pro", "iphone-17-pro"},
	{"", ""},
}

// Optimizing is only safe if both versions agree, so test them the same way.
func TestSlugVersionsAgree(t *testing.T) {
	for _, c := range cases {
		for name, f := range map[string]func(string) string{"Naive": Naive, "Fast": Fast} {
			if got := f(c.in); got != c.want {
				t.Errorf("%s(%q) = %q, want %q", name, c.in, got, c.want)
			}
		}
	}
}

const product = "Men's Classic Fit Oxford Shirt - Light Blue (Size XL) 2026 Edition"

// b.Loop (Go 1.24+) runs the body as many times as needed for a stable
// measurement and keeps the compiler from optimizing the call away.
func BenchmarkNaive(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		Naive(product)
	}
}

func BenchmarkFast(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		Fast(product)
	}
}
