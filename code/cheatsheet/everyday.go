package cheatsheet

import (
	"bufio"
	"cmp"
	crand "crypto/rand"
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"slices"
	"strconv"
	"time"
)

// Part 1B: Everyday Basics. Snippets shown on cheatsheet.html.

type Point struct{ X, Y int }

func printVerbs() {
	p := Point{1, 2}
	fmt.Printf("%v | %+v | %T\n", p, p, p)
	fmt.Printf("%q %x %08.3f\n", "hi", 255, 3.14159)
	fmt.Printf("|%-6s|%5d|\n", "id", 42) // left / right aligned
}

func readLines() ([]string, error) {
	var lines []string
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines, sc.Err()
}

func timeLayouts() (string, time.Time, time.Time, error) {
	t, err := time.Parse(time.DateOnly, "2026-12-29")
	s := t.Format("02 Jan 2006 15:04") // layout = the reference time
	due := t.Add(90 * time.Minute)
	nextMonth := t.AddDate(0, 1, 0)
	return s, due, nextMonth, err
}

type TreeNode struct {
	Val         int
	Left, Right *TreeNode
}

func depth(n *TreeNode) int {
	if n == nil {
		return 0 // base case first
	}
	return 1 + max(depth(n.Left), depth(n.Right))
}

var orderID = regexp.MustCompile(`ORD-(\d+)`) // compile once

func parseBits(text string) (int64, bool, []string, error) {
	n, err := strconv.ParseInt("ff", 16, 64) // base 16, int64
	if err != nil {
		return 0, false, nil, err
	}
	b, err := strconv.ParseBool("true")
	m := orderID.FindStringSubmatch(text) // nil if no match
	return n, b, m, err
}

type Player struct {
	Name  string
	Score int
}

func rank(players []Player) {
	slices.SortFunc(players, func(a, b Player) int {
		return cmp.Or(
			cmp.Compare(b.Score, a.Score), // high score first
			cmp.Compare(a.Name, b.Name),   // then A to Z
		)
	})
}

func randoms() (int, int, string) {
	roll := rand.IntN(6) + 1         // math/rand/v2: 1..6
	r := rand.New(rand.NewPCG(1, 2)) // seeded: same every run
	token := crand.Text()            // crypto/rand: for secrets
	return roll, r.IntN(100), token
}
