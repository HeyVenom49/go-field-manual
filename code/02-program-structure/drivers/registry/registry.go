// Package registry is a tiny version of how database/sql keeps track of drivers.
package registry

import "sort"

var drivers = map[string]string{}

// Register is called by driver packages from their init() functions.
func Register(name, description string) { drivers[name] = description }

// Names lists the registered drivers in sorted order.
func Names() []string {
	names := make([]string, 0, len(drivers))
	for n := range drivers {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
