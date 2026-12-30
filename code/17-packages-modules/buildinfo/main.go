// Every package has an import path = module path + directory.
package main

import (
	"fmt"
	"reflect"
	"runtime/debug"
	"strings"
)

type Probe struct{}

func main() {
	info, ok := debug.ReadBuildInfo() // module info embedded in every binary
	if ok {
		fmt.Println("module path:", info.Main.Path)
		fmt.Println("dependencies:", len(info.Deps))
	}
	fmt.Println("this package:", reflect.TypeOf(Probe{}).PkgPath())
	fmt.Println("stdlib package:", reflect.TypeOf(strings.Builder{}).PkgPath())
}
