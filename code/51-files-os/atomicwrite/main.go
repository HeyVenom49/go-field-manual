// Writing a file so readers never see half of it: write a temp file in the
// same directory, flush it to disk, then rename it over the target. rename
// within one filesystem is atomic: readers see the old file or the new
// one, never a mix. Config files, caches and state files need this.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// WriteFileAtomic replaces path with data, or leaves it untouched on error.
func WriteFileAtomic(path string, data io.Reader, perm os.FileMode) (err error) {
	dir, name := filepath.Split(path)
	tmp, err := os.CreateTemp(dir, "."+name+".tmp-*") // same dir → same filesystem
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name()) // never leave temp files behind
		}
	}()
	if _, err = io.Copy(tmp, data); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	if err = tmp.Chmod(perm); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil { // data on disk before the rename
		return fmt.Errorf("sync: %w", err)
	}
	if err = tmp.Close(); err != nil { // Close can report write errors too
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// failingReader simulates a crash or full disk halfway through.
type failingReader struct{ r io.Reader }

func (f failingReader) Read(p []byte) (int, error) {
	n, err := f.r.Read(p)
	if err == io.EOF {
		return n, errors.New("disk full")
	}
	return n, err
}

func main() {
	dir, err := os.MkdirTemp("", "atomic-demo-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "config.json")

	show := func(label string) {
		b, _ := os.ReadFile(path)
		fi, _ := os.Stat(path)
		entries, _ := os.ReadDir(dir)
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		fmt.Printf("%-30s content=%s mode=%v files=%v\n", label, b, fi.Mode().Perm(), names)
	}

	must(WriteFileAtomic(path, strings.NewReader(`{"v":1}`), 0o600))
	show("after first write:")

	must(WriteFileAtomic(path, strings.NewReader(`{"v":2}`), 0o600))
	show("after replacing:")

	err = WriteFileAtomic(path, failingReader{strings.NewReader(`{"v":3, "half`)}, 0o600)
	fmt.Println("failed write returned:", err)
	show("after the failed write:")

	// The naive way: os.WriteFile truncates first, so a failure (or a crash,
	// or a concurrent reader) sees an empty or partial file.
	f, _ := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0o600)
	f.WriteString(`{"v":4, "ha`) // crash here...
	f.Close()
	show("naive write interrupted:")

	_, err = os.ReadFile(filepath.Join(dir, "missing.json"))
	fmt.Println("missing file is fs.ErrNotExist:", errors.Is(err, os.ErrNotExist))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
