// os.Args holds the program name and its arguments. main passes them to run,
// which is what tests call; here main calls it with a fixed list so the
// output is repeatable (go run . greet Asha --shout).
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	// In a real program: os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
	for _, args := range [][]string{{"greet", "Asha", "--shout"}, {"greet"}, {}} {
		fmt.Println(strings.TrimSpace("$ app " + strings.Join(args, " ")))
		code := run(args, os.Stdout, os.Stdout) // stderr shown inline for the demo
		fmt.Println("exit code", code)
	}
	_ = os.Args // os.Args[0] is the program path; os.Args[1:] are the arguments
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[0] != "greet" {
		fmt.Fprintln(stderr, "usage: app greet NAME [--shout]")
		return 2 // 2 is the usual exit code for bad usage
	}
	msg := "hello, " + args[1]
	if len(args) > 2 && args[2] == "--shout" {
		msg = strings.ToUpper(msg) + "!"
	}
	fmt.Fprintln(stdout, msg)
	return 0
}
