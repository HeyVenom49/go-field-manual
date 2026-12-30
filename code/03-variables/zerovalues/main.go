// Every variable starts with a usable "zero value". There is no undefined.
package main

import (
	"fmt"
	"time"
)

type Config struct {
	Port    int
	Host    string
	Debug   bool
	Timeout time.Duration
	Tags    []string
}

func main() {
	var count int
	var price float64
	var name string
	var active bool
	var user *Config
	var tags []string
	var byID map[int]string
	var cfg Config

	fmt.Printf("int=%v float64=%v string=%q bool=%v\n", count, price, name, active)
	fmt.Printf("pointer=%v slice=%v (nil? %v) map=%v (nil? %v)\n", user, tags, tags == nil, byID, byID == nil)
	fmt.Printf("struct=%+v\n", cfg)

	// Zero values are usable: appending to a nil slice and reading a nil map both work.
	tags = append(tags, "beta")
	fmt.Println("tags after append:", tags, "| missing key reads zero:", byID[7] == "")

	// The classic trap: a zero Timeout means "no timeout at all", not "fail fast".
	if cfg.Timeout == 0 {
		fmt.Println("warning: Timeout is 0, requests could hang forever")
	}
}
