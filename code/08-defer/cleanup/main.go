// defer puts cleanup right next to setup, so every return path runs it.
package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type Conn struct{ name string }

func open(name string) (*Conn, error) {
	fmt.Println("open", name)
	return &Conn{name}, nil
}
func (c *Conn) Close() { fmt.Println("close", c.name) }

var mu sync.Mutex
var balance = 100

func timeTrack(start time.Time, name string) {
	elapsed := time.Since(start)
	fmt.Printf("%s took < 1s: %v\n", name, elapsed < time.Second)
}

func transfer(amount int) error {
	defer timeTrack(time.Now(), "transfer") // time.Now() is evaluated right here

	conn, err := open("db")
	if err != nil {
		return err
	}
	defer conn.Close() // runs on every return below

	mu.Lock()
	defer mu.Unlock() // the lock can't be forgotten, even on an early return

	if amount > balance {
		return errors.New("insufficient funds") // Unlock and Close still run
	}
	balance -= amount
	return nil
}

func main() {
	fmt.Println("result:", transfer(500))
	fmt.Println("result:", transfer(30), "balance:", balance)
}
