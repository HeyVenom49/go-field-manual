// Cursor (keyset) pagination: the client gets an opaque cursor for the next
// page instead of an offset. Pages stay correct while rows are inserted, and
// the database seeks by index instead of skipping N rows.
package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
)

type Product struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Page struct {
	Items      []Product `json:"items"`
	NextCursor string    `json:"next_cursor,omitempty"`
}

var db = []Product{{1, "kettle"}, {2, "toaster"}, {4, "mug"}, {7, "pan"}, {9, "tray"}}

// list is "SELECT … WHERE id > $after ORDER BY id LIMIT $limit" in SQL.
func list(cursor string, limit int) (Page, error) {
	after := 0
	if cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil {
			return Page{}, fmt.Errorf("invalid cursor")
		}
		if after, err = strconv.Atoi(string(raw)); err != nil {
			return Page{}, fmt.Errorf("invalid cursor")
		}
	}
	i := sort.Search(len(db), func(i int) bool { return db[i].ID > after })
	end := min(i+limit, len(db))
	p := Page{Items: db[i:end]}
	if end < len(db) { // more rows exist: hand out a cursor for them
		last := strconv.Itoa(p.Items[len(p.Items)-1].ID)
		p.NextCursor = base64.RawURLEncoding.EncodeToString([]byte(last))
	}
	return p, nil
}

func main() {
	cursor := ""
	for n := 1; ; n++ {
		p, err := list(cursor, 2)
		if err != nil {
			panic(err)
		}
		b, _ := json.Marshal(p)
		fmt.Printf("GET /products?limit=2&cursor=%s\n  page %d: %s\n", cursor, n, b)
		if p.NextCursor == "" {
			break
		}
		cursor = p.NextCursor
	}
	_, err := list("%%%", 2)
	fmt.Println("tampered cursor:", err)
}
