// The blank import (_) runs a package's init() without using any of its names.
// This is exactly how `import _ "github.com/jackc/pgx/v5/stdlib"` works.
package main

import (
	"fmt"

	_ "goguide/02-program-structure/drivers/postgres" // imported only for its side effect

	"goguide/02-program-structure/drivers/registry"
)

func init() {
	fmt.Println("main: init()")
}

func main() {
	fmt.Println("main: available drivers:", registry.Names())
}
