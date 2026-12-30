// Recursion without a base case never stops. Go has no tail-call
// optimization, so every call keeps its frame until the stack limit
// (1 GB on 64-bit systems) is reached. SetMaxStack lowers it to fail fast.
package main

import "runtime/debug"

func countDown(n int) int {
	return countDown(n-1) + 1 // forgot: if n == 0 { return 0 }
}

func main() {
	debug.SetMaxStack(1 << 20) // 1 MB, so the crash comes quickly
	countDown(10)
}
