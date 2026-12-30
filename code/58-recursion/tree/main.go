// Trees are where recursion shines: a folder holds folders, a comment holds
// replies, a JSON object holds objects. Each level is the same problem again.
package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"goguide/58-recursion/walk"
)

func main() {
	site := &walk.Node{Name: "site", Children: []*walk.Node{
		{Name: "index.html", Size: 12},
		{Name: "assets", Children: []*walk.Node{
			{Name: "app.js", Size: 240},
			{Name: "img", Children: []*walk.Node{{Name: "logo.png", Size: 80}}},
		}},
	}}
	fmt.Println(strings.Join(walk.Paths(site), "\n"))
	fmt.Println("total size:", walk.TotalSize(site), "| iterative:", walk.TotalSizeIter(site))

	// Recursing into decoded JSON: count every key at any depth.
	var doc any
	json.Unmarshal([]byte(`{"user":{"name":"Asha","tags":["a","b"],"address":{"city":"Pune","pin":"411001"}},"ok":true}`), &doc)
	keys := collectKeys(doc, "")
	slices.Sort(keys)
	fmt.Println(keys)
}

func collectKeys(v any, prefix string) []string {
	var out []string
	switch x := v.(type) {
	case map[string]any:
		for k, child := range x {
			out = append(out, prefix+k)
			out = append(out, collectKeys(child, prefix+k+".")...)
		}
	case []any:
		for i, child := range x {
			out = append(out, collectKeys(child, fmt.Sprintf("%s%d.", prefix, i))...)
		}
	}
	return out // strings, numbers and bools: base case, no keys
}
