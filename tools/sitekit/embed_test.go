package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmbedFillsCodeAndOutput(t *testing.T) {
	root := site(t)
	b, _ := os.ReadFile(filepath.Join(root, page))
	s := string(b)
	start := strings.Index(s, `<figure class="code"`)
	end := strings.Index(s, `</figure>`) + len(`</figure>`)
	empty := `<figure class="code" data-src="01-demo/hello/main.go"><pre><code class="language-go"></code></pre>` +
		`<pre class="output" data-run="01-demo/hello">stale</pre></figure>`
	write(t, root, page, s[:start]+empty+s[end:])

	n, err := Embed(root)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("embedded %d figures, want 1", n)
	}
	if probs := Check(root, CheckOptions{RunCode: true}); len(probs) != 0 {
		t.Fatalf("after embed want no problems, got %+v", probs)
	}
	got, _ := os.ReadFile(filepath.Join(root, page))
	if !strings.Contains(string(got), "&lt;world&gt; &amp; co") {
		t.Fatal("output was not HTML-escaped")
	}
}

func TestEmbedIsIdempotent(t *testing.T) {
	root := site(t)
	if _, err := Embed(root); err != nil {
		t.Fatal(err)
	}
	a, _ := os.ReadFile(filepath.Join(root, page))
	if _, err := Embed(root); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(root, page))
	if string(a) != string(b) {
		t.Fatal("second embed changed the page")
	}
}

func TestEmbedMissingFileIsError(t *testing.T) {
	root := site(t)
	edit(t, root, page, `data-src="01-demo/hello/main.go"`, `data-src="01-demo/nope/main.go"`)
	if _, err := Embed(root); err == nil {
		t.Fatal("want error for missing code file")
	}
}

const practicePage = `<!DOCTYPE html><html lang="en"><head><title>Practice</title></head><body>` +
	`<figure class="code" data-src="01-demo/hello/main.go"><pre><code class="language-go">%s</code></pre></figure>` +
	`</body></html>`

func TestEmbedFillsPracticePage(t *testing.T) {
	root := site(t)
	write(t, root, "practice.html", fmt.Sprintf(practicePage, ""))
	if _, err := Embed(root); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(root, "practice.html"))
	src, _ := os.ReadFile(filepath.Join(root, "code/01-demo/hello/main.go"))
	if !strings.Contains(string(got), html.EscapeString(strings.TrimRight(string(src), "\n"))) {
		t.Fatalf("practice.html figure was not filled:\n%s", got)
	}
}

func TestCheckPracticePageStaleCode(t *testing.T) {
	root := site(t)
	write(t, root, "practice.html", fmt.Sprintf(practicePage, "package stale"))
	wantProblem(t, Check(root, CheckOptions{}), "code differs from code/01-demo/hello/main.go")
}
