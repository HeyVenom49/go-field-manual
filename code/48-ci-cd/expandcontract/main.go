// Renaming a column without downtime: expand → migrate → contract.
// During a rolling deploy, old (v1) and new (v2) pods run at the same time
// against the same database, so every schema step must work for both.
// The "table" is a slice of maps standing in for SQL.
package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

type Row map[string]string

type Table struct {
	cols []string
	rows []Row
}

func (t *Table) has(col string) bool { return slices.Contains(t.cols, col) }

func (t *Table) insert(r Row) error {
	for k := range r {
		if !t.has(k) {
			return fmt.Errorf("column %q does not exist", k)
		}
	}
	t.rows = append(t.rows, r)
	return nil
}

// v1 is the old code: knows only "name".
type v1 struct{ t *Table }

func (a v1) create(n string) error { return a.t.insert(Row{"name": n}) }
func (a v1) read(i int) (string, error) {
	if !a.t.has("name") {
		return "", errors.New(`column "name" does not exist`)
	}
	return a.t.rows[i]["name"], nil
}

// v2 is the new code, written for the transition: writes both columns,
// reads full_name and falls back to name for rows not yet backfilled.
type v2 struct{ t *Table }

func (a v2) create(n string) error {
	r := Row{"full_name": n}
	if a.t.has("name") {
		r["name"] = n
	}
	return a.t.insert(r)
}
func (a v2) read(i int) (string, error) {
	if v := a.t.rows[i]["full_name"]; v != "" {
		return v, nil
	}
	return a.t.rows[i]["name"], nil
}

type app interface {
	create(string) error
	read(int) (string, error)
}

func check(stage string, t *Table, apps ...app) {
	fmt.Printf("%-44s", stage)
	var res []string
	for _, a := range apps {
		name := map[bool]string{true: "v1", false: "v2"}[isV1(a)]
		err := a.create(fmt.Sprintf("user-%d", len(t.rows)))
		got, rerr := a.read(0)
		switch {
		case err != nil:
			res = append(res, fmt.Sprintf("%s write FAILS (%v)", name, err))
		case rerr != nil:
			res = append(res, fmt.Sprintf("%s read FAILS (%v)", name, rerr))
		default:
			res = append(res, fmt.Sprintf("%s ok (row 0 = %s)", name, got))
		}
	}
	fmt.Println(strings.Join(res, ", "))
}

func isV1(a app) bool { _, ok := a.(v1); return ok }

func backfill(t *Table) {
	for _, r := range t.rows {
		if r["full_name"] == "" {
			r["full_name"] = r["name"]
		}
	}
}

func missing(t *Table) int {
	n := 0
	for _, r := range t.rows {
		if r["full_name"] == "" {
			n++
		}
	}
	return n
}

func main() {
	fmt.Println("Unsafe: rename in one step while v1 pods are still running")
	bad := &Table{cols: []string{"name"}, rows: []Row{{"name": "asha"}}}
	bad.cols = []string{"full_name"} // ALTER TABLE users RENAME name TO full_name
	for _, r := range bad.rows {
		r["full_name"] = r["name"]
		delete(r, "name")
	}
	check("after RENAME, v1 and v2 running:", bad, v1{bad}, v2{bad})

	fmt.Println("\nSafe: expand → migrate → contract")
	t := &Table{cols: []string{"name"}, rows: []Row{{"name": "asha"}}}
	check("0. start (v1 only):", t, v1{t})

	t.cols = append(t.cols, "full_name") // 1. expand: ADD COLUMN full_name (nullable)
	check("1. ADD COLUMN full_name; deploy v2:", t, v1{t}, v2{t})

	backfill(t) // 2. backfill in batches
	check("2. backfill full_name from name:", t, v1{t}, v2{t})
	fmt.Println("   rows v1 wrote since the backfill, still missing full_name:", missing(t))

	// 3. rollout finished: only v2 runs. Backfill once more for rows v1
	// wrote during the rollout, and verify before dropping anything.
	backfill(t)
	fmt.Println("3. v1 gone; final backfill; rows missing full_name:", missing(t))
	t.cols = []string{"full_name"} // 4. contract: DROP COLUMN name
	for _, r := range t.rows {
		delete(r, "name")
	}
	check("4. DROP COLUMN name (v2 only):", t, v2{t})
	fmt.Println("final columns:", t.cols, "rows:", len(t.rows), "first row:", slices.Sorted(maps.Keys(t.rows[0])))
}
