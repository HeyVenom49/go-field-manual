// Running other programs with os/exec: feeding stdin, capturing output,
// reading exit codes, timeouts, and piping one process into another.
// To stay portable, the "other program" is this binary itself, re-run in
// child mode (CHILD=upper|count|fail|sleep), the same trick Go's own tests use.
package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

func child(mode string) {
	switch mode {
	case "upper": // like tr a-z A-Z
		io.Copy(os.Stdout, upperReader{os.Stdin})
	case "count": // like wc -l
		n := 0
		for sc := bufio.NewScanner(os.Stdin); sc.Scan(); n++ {
		}
		fmt.Println(n, "lines")
	case "fail":
		fmt.Fprintln(os.Stderr, "config file not found")
		os.Exit(3)
	case "sleep":
		time.Sleep(time.Minute)
	}
	os.Exit(0)
}

type upperReader struct{ r io.Reader }

func (u upperReader) Read(p []byte) (int, error) {
	n, err := u.r.Read(p)
	copy(p, bytes.ToUpper(p[:n]))
	return n, err
}

func self(ctx context.Context, mode string) *exec.Cmd {
	exe, _ := os.Executable()
	cmd := exec.CommandContext(ctx, exe) // never build commands via a shell string
	cmd.Env = append(os.Environ(), "CHILD="+mode)
	return cmd
}

func main() {
	if mode := os.Getenv("CHILD"); mode != "" {
		child(mode)
	}
	ctx := context.Background()

	// 1. stdin in, stdout out.
	cmd := self(ctx, "upper")
	cmd.Stdin = strings.NewReader("hello from the parent\n")
	out, err := cmd.Output()
	fmt.Printf("1. output: %q err: %v\n", out, err)

	// 2. A failing command: exit code and stderr.
	cmd = self(ctx, "fail")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err = cmd.Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		fmt.Printf("2. exit code %d, stderr: %q\n", exitErr.ExitCode(), stderr.String())
	}

	// 3. A timeout: the context kills the process.
	tctx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	err = self(tctx, "sleep").Run()
	fmt.Printf("3. killed after timeout: %v (ctx: %v, took < 5s: %v)\n", err, tctx.Err(), time.Since(start) < 5*time.Second)

	// 4. A pipeline: upper | count, connected process to process.
	up, count := self(ctx, "upper"), self(ctx, "count")
	up.Stdin = strings.NewReader("a\nb\nc\n")
	pipe, _ := up.StdoutPipe()
	count.Stdin = pipe
	var res bytes.Buffer
	count.Stdout = &res
	must(count.Start())
	must(up.Run()) // Run = Start + Wait; Wait closes the pipe when up exits
	must(count.Wait())
	fmt.Printf("4. pipeline result: %q\n", res.String())

	// 5. A program that isn't installed.
	_, err = exec.LookPath("definitely-not-installed-tool")
	fmt.Println("5. missing tool is exec.ErrNotFound:", errors.Is(err, exec.ErrNotFound))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
