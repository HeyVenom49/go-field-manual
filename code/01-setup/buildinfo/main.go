// The compiled binary knows which Go version built it and which OS/CPU it targets.
// Cross-compile for a Linux server from a Mac with: GOOS=linux GOARCH=amd64 go build
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("built with:", runtime.Version())
	fmt.Println("target:    ", runtime.GOOS+"/"+runtime.GOARCH)
	fmt.Println("CPUs seen: ", runtime.NumCPU())
}
