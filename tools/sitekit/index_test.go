package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildIndex(t *testing.T) {
	entries, err := BuildIndex("testdata/good")
	if err != nil {
		t.Fatal(err)
	}
	count := map[string]int{}
	for _, e := range entries {
		count[e.Kind]++
		if e.Slug != "01-demo" || e.Title != "Demo" {
			t.Errorf("entry has slug %q title %q, want 01-demo/Demo", e.Slug, e.Title)
		}
	}
	if count["topic"] != 1 || count["heading"] != 7 || count["question"] != 10 {
		t.Fatalf("counts = %v, want 1 topic, 7 headings, 10 questions", count)
	}
	for _, e := range entries {
		if e.Kind == "heading" && e.Text == "Gotchas" && e.Anchor != "gotchas" {
			t.Errorf("Gotchas heading anchor = %q", e.Anchor)
		}
		if e.Kind == "question" && e.Anchor != "interview" {
			t.Errorf("question anchor = %q", e.Anchor)
		}
	}
}

func TestBuildIndexUnescapesAndStripsTags(t *testing.T) {
	root := site(t)
	edit(t, root, page, `<h2>Use case</h2>`, `<h2>Maps &amp; <code>sync.Map</code></h2>`)
	entries, err := BuildIndex(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Anchor == "use-case" && e.Kind == "heading" {
			if e.Text != "Maps & sync.Map" {
				t.Fatalf("text = %q", e.Text)
			}
			return
		}
	}
	t.Fatal("use-case heading not found")
}

func TestWriteIndex(t *testing.T) {
	root := site(t)
	n, err := WriteIndex(root)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, "assets/js/search-index.js"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	const prefix = "window.SEARCH_INDEX = "
	if !strings.HasPrefix(s, "/* GENERATED") || !strings.Contains(s, prefix) {
		t.Fatalf("bad file start: %.80q", s)
	}
	body := strings.TrimSuffix(strings.TrimSpace(s[strings.Index(s, prefix)+len(prefix):]), ";")
	var got []Entry
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("not JSON: %v", err)
	}
	if len(got) != n || n != 18 {
		t.Fatalf("n=%d len=%d, want 18", n, len(got))
	}
}
