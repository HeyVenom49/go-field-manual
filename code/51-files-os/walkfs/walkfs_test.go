package walkfs

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

// An in-memory file system: no disk, no cleanup, fully controlled.
var memFS = fstest.MapFS{
	"index.md":        {Data: []byte("# Home\n\nWelcome to the docs.\n")},
	"guide/intro.md":  {Data: []byte("# Intro\n\nThree words here.\n")},
	"guide/draft.md":  {Data: []byte("draft: true\n# WIP\n")},
	"guide/notes.txt": {Data: []byte("not markdown")},
	".git/config.md":  {Data: []byte("# should be skipped")},
	"guide/empty.md":  {Data: []byte("no title line at all\n")},
}

func TestIndexMapFS(t *testing.T) {
	pages, err := Index(memFS)
	if err != nil {
		t.Fatal(err)
	}
	want := []Page{
		{Path: "guide/empty.md", Title: "(untitled)", Words: 5},
		{Path: "guide/intro.md", Title: "Intro", Words: 3},
		{Path: "index.md", Title: "Home", Words: 4},
	}
	if len(pages) != len(want) {
		t.Fatalf("got %d pages %+v, want %d", len(pages), pages, len(want))
	}
	for i := range want {
		if pages[i] != want[i] {
			t.Errorf("page %d = %+v, want %+v", i, pages[i], want[i])
		}
	}
}

//go:embed testdata/site
var siteFS embed.FS

// The same function works on files compiled into the binary...
func TestIndexEmbedFS(t *testing.T) {
	sub, err := fs.Sub(siteFS, "testdata/site")
	if err != nil {
		t.Fatal(err)
	}
	pages, err := Index(sub)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 2 || pages[0].Title != "Deploying" || pages[1].Title != "Getting started" {
		t.Fatalf("got %+v", pages)
	}
	t.Logf("embedded: %+v", pages)
}

// ...and on a real directory.
func TestIndexDirFS(t *testing.T) {
	pages, err := Index(os.DirFS("testdata/site"))
	if err != nil || len(pages) != 2 {
		t.Fatalf("got %+v, %v", pages, err)
	}
}

// fstest.TestFS checks that a file system implementation behaves correctly.
func TestMapFSIsValid(t *testing.T) {
	if err := fstest.TestFS(memFS, "index.md", "guide/intro.md"); err != nil {
		t.Fatal(err)
	}
}

// os.Root (Go 1.24) confines file access to one directory: a user-supplied
// name like "../../etc/passwd" cannot escape it.
func TestRootBlocksTraversal(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "ok.txt"), []byte("fine"), 0o600)
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if _, err := root.Open("ok.txt"); err != nil {
		t.Fatalf("inside the root: %v", err)
	}
	_, err = root.Open("../../etc/passwd")
	if err == nil {
		t.Fatal("escaped the root")
	}
	t.Logf("escape attempt: %v", errors.Unwrap(err))
}
