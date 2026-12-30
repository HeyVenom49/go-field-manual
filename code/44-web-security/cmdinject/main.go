// Command injection: never build a shell command line from user input.
// exec.Command with separate arguments runs the program directly, with no
// shell to interpret ; | $( ) and friends.
package main

import (
	"fmt"
	"os/exec"
	"regexp"
)

var validName = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}\.txt$`)

func main() {
	filename := `report.txt; echo PWNED`

	// VULNERABLE: the shell parses the whole string, so "; echo PWNED" runs too.
	out, _ := exec.Command("sh", "-c", "echo processing "+filename).CombinedOutput()
	fmt.Printf("via sh -c:     %s", out)

	// Fix 1: no shell. The whole input is one argument, a plain string.
	out, _ = exec.Command("echo", "processing", filename).CombinedOutput()
	fmt.Printf("argument list: %s", out)

	// Fix 2: validate against an allowlist before using input at all.
	fmt.Println("allowlist ok?", validName.MatchString(filename), validName.MatchString("report.txt"))
}
