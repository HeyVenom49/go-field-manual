// Build tags choose which files are compiled. `go run .` uses payments_live.go;
// `go run -tags sandbox .` swaps in payments_sandbox.go instead.
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("payment gateway:", gateway())
	// File suffixes are implicit constraints: net_linux.go builds only on Linux.
	fmt.Println("GOOS/GOARCH known at build time:", runtime.GOOS != "" && runtime.GOARCH != "")
}
