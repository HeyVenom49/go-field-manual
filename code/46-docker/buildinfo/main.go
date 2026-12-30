// What a binary knows about how it was built. Print this at startup or
// behind a /version endpoint so you always know what's running.
//
//	go build -ldflags "-X main.version=v1.4.0" ./46-docker/buildinfo
package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
)

var version = "dev" // overwritten by -ldflags "-X main.version=..."

func main() {
	fmt.Println("version:", version)
	fmt.Println("go:     ", runtime.Version())

	bi, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("no build info (built without module support)")
		return
	}
	fmt.Println("module: ", bi.Main.Path)
	// Settings record how it was built: CGO, target OS/arch, flags, and the
	// VCS revision when built from a git checkout.
	for _, s := range bi.Settings {
		if slices.Contains([]string{"CGO_ENABLED", "GOOS", "GOARCH", "-trimpath"}, s.Key) || strings.HasPrefix(s.Key, "vcs.") {
			fmt.Printf("  %s=%s\n", s.Key, s.Value)
		}
	}
	// In a container with a CPU limit, Go 1.25+ lowers this automatically.
	fmt.Println("GOMAXPROCS matches CPU count:", runtime.GOMAXPROCS(0) == runtime.NumCPU())
}
