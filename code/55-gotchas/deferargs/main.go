// defer evaluates its arguments immediately but runs the call at return,
// in reverse order. Deferred closures see later changes; deferred calls
// with arguments don't. And recover works only inside a deferred function.
package main

import (
	"errors"
	"fmt"
)

func order() {
	for i := range 3 {
		defer fmt.Print(i, " ") // LIFO: prints 2 1 0
	}
}

func args() {
	x := 1
	defer fmt.Println("defer with argument sees x =", x) // x evaluated now
	defer func() { fmt.Println("defer closure sees x =", x) }()
	x = 2
}

// Named results can be changed by a deferred function after return.
func safeDivide(a, b int) (q int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	return a / b, nil
}

func closeAndReport() (err error) {
	defer func() {
		// The common pattern for keeping a Close error from a file you wrote.
		err = errors.Join(err, errors.New("close failed"))
	}()
	return nil
}

func main() {
	order()
	fmt.Println()
	args()
	fmt.Println(safeDivide(10, 2))
	fmt.Println(safeDivide(1, 0))
	fmt.Println("closeAndReport:", closeAndReport())

	// recover outside a deferred call does nothing:
	fmt.Println("recover() in normal code returns", recover())
}
