// Package pipeline is exercise 37.
package pipeline

// Squares sends the square of each number on the returned channel, in order,
// from a new goroutine, and closes the channel when done.
func Squares(nums []int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out) // the sender closes, so the receiver's range ends
		for _, n := range nums {
			out <- n * n
		}
	}()
	return out // returned immediately; values arrive as they're read
}
