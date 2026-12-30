package main

// welcome is what the shop says when it starts.
// It lives in its own file, but in the same package (main) as main.go,
// so main can call it without importing anything.
func welcome() string {
	return banner() + " is open for orders"
}
