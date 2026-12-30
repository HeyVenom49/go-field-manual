// Package postgres registers itself as soon as it is imported.
package postgres

import (
	"fmt"

	"goguide/02-program-structure/drivers/registry"
)

func init() {
	fmt.Println("postgres: init() registering driver")
	registry.Register("postgres", "PostgreSQL wire protocol")
}
