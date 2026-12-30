// Package walkfs indexes the Markdown pages of a docs site. It takes an
// fs.FS instead of a directory path, so the same code reads a real folder
// (os.DirFS), files embedded in the binary (embed.FS), a zip archive, or an
// in-memory map in tests (fstest.MapFS).
package walkfs

import (
	"bufio"
	"io/fs"
	"path"
	"strings"
)

type Page struct {
	Path  string
	Title string
	Words int // body words, not counting the title
}

// Index returns every published .md page, in lexical path order (WalkDir's
// order). It skips hidden directories like .git and pages marked as drafts.
func Index(fsys fs.FS) ([]Page, error) {
	var pages []Page
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err // a directory we couldn't read
		}
		if d.IsDir() {
			if p != "." && strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir // don't descend into .git, .cache, …
			}
			return nil
		}
		if path.Ext(p) != ".md" {
			return nil
		}
		page, publish, err := readPage(fsys, p)
		if err != nil {
			return err
		}
		if publish {
			pages = append(pages, page)
		}
		return nil
	})
	return pages, err
}

func readPage(fsys fs.FS, p string) (Page, bool, error) {
	f, err := fsys.Open(p)
	if err != nil {
		return Page{}, false, err
	}
	defer f.Close()
	page := Page{Path: p, Title: "(untitled)"}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line == "draft: true" {
			return Page{}, false, nil
		}
		if title, ok := strings.CutPrefix(line, "# "); ok && page.Title == "(untitled)" {
			page.Title = title
			continue
		}
		page.Words += len(strings.Fields(line))
	}
	return page, true, sc.Err()
}
