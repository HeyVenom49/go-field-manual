// Path traversal: "../../etc/passwd" in a filename parameter. os.Root
// (Go 1.24) confines every file operation to one directory, including
// through symlinks, so ".." can't escape it.
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	base, _ := os.MkdirTemp("", "uploads")
	defer os.RemoveAll(base)
	os.WriteFile(filepath.Join(base, "invoice-17.pdf"), []byte("%PDF invoice"), 0o600)
	secret := filepath.Join(filepath.Dir(base), "guide-secret.txt")
	os.WriteFile(secret, []byte("DB_PASSWORD=hunter2"), 0o600)
	defer os.Remove(secret)

	requested := "../guide-secret.txt" // from ?file=…

	// VULNERABLE: filepath.Join cleans the path but happily walks out of base.
	data, err := os.ReadFile(filepath.Join(base, requested))
	fmt.Printf("filepath.Join: %q err=%v\n", data, err)

	// Fix: open files through an os.Root.
	root, err := os.OpenRoot(base)
	if err != nil {
		panic(err)
	}
	defer root.Close()
	if _, err := root.Open(requested); err != nil {
		fmt.Println("os.Root:       blocked:", err)
	}
	f, err := root.Open("invoice-17.pdf")
	if err == nil {
		buf := make([]byte, 12)
		n, _ := f.Read(buf)
		f.Close()
		fmt.Printf("os.Root:       allowed: %q\n", buf[:n])
	}
	fmt.Println("filepath.IsLocal(requested):", filepath.IsLocal(requested))
}
