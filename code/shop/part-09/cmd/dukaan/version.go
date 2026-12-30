package main

// version is the shop's version. It's a var, not a const, so a release
// build can set it: go build -ldflags "-X main.version=1.2.0".
var version = "0.1.0"

// banner is the first line the program prints.
func banner() string {
	return "dukaan " + version
}
