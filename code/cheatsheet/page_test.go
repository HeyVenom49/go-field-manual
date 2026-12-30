package cheatsheet

import (
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var reGoBlock = regexp.MustCompile(`(?s)<code class="language-go">(.*?)</code>`)

// normalize drops indentation and blank lines, so a snippet indented inside
// a test function matches the same snippet shown flush-left on the page.
func normalize(s string) []string {
	var out []string
	for line := range strings.Lines(s) {
		if l := strings.TrimSpace(line); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func containsRun(hay, needle []string) bool {
	for i := 0; i+len(needle) <= len(hay); i++ {
		match := true
		for j := range needle {
			if hay[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// TestPageSnippetsAreReal fails if cheatsheet.html shows a Go snippet that
// doesn't appear, line for line, in this folder's compiled code.
func TestPageSnippetsAreReal(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("..", "..", "cheatsheet.html"))
	if err != nil {
		t.Skip("cheatsheet.html not written yet")
	}
	var src []string
	filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".go") && p != "page_test.go" {
			b, _ := os.ReadFile(p)
			src = append(src, normalize(string(b))...)
		}
		return nil
	})
	blocks := reGoBlock.FindAllStringSubmatch(string(page), -1)
	if len(blocks) < 30 {
		t.Fatalf("found only %d Go blocks on the page", len(blocks))
	}
	for _, m := range blocks {
		snippet := normalize(html.UnescapeString(m[1]))
		if !containsRun(src, snippet) {
			t.Errorf("snippet not found in code/cheatsheet:\n%s", strings.Join(snippet, "\n"))
		}
	}
	t.Logf("%d snippets on the page, all found in compiled code", len(blocks))
}
