// recover only works in the goroutine that panicked. A background goroutine
// must protect itself, or its panic crashes the whole program.
package main

import (
	"fmt"
	"sort"
	"sync"
)

// safeGo runs f in a goroutine and turns a panic into an error report.
func safeGo(wg *sync.WaitGroup, report func(error), f func()) {
	wg.Go(func() {
		defer func() {
			if r := recover(); r != nil {
				report(fmt.Errorf("background job panicked: %v", r))
			}
		}()
		f()
	})
}

func main() {
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		errs []string
	)
	report := func(err error) {
		mu.Lock()
		defer mu.Unlock()
		errs = append(errs, err.Error())
	}

	safeGo(&wg, report, func() { fmt.Println("send welcome email: ok") })
	safeGo(&wg, report, func() {
		var jobs []string
		_ = jobs[5] // bug in a background job
	})
	wg.Wait()

	sort.Strings(errs)
	fmt.Println("reported:", errs)
	fmt.Println("server still running")
}
