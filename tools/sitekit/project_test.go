package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// projectPage builds a project.html that links the given checkpoints and
// holds n Q&As, cycling through the three levels.
func projectPage(n int, checkpoints ...string) string {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html><html><body><main>\n")
	for _, c := range checkpoints {
		fmt.Fprintf(&b, "<a href=\"code/shop/%s/\">%s</a>\n", c, c)
	}
	levels := []string{"fresher", "mid", "experienced"}
	for i := range n {
		fmt.Fprintf(&b, "<details class=\"qa\" data-level=\"%s\"><summary>Q%d?</summary><div class=\"answer\">\n  <p><b>Short answer:</b> yes.</p>\n</div></details>\n", levels[i%3], i)
	}
	b.WriteString("</main></body></html>\n")
	return b.String()
}

func TestProjectPage(t *testing.T) {
	good := projectPage(12, "part-00")
	cases := []struct {
		name, page, want string
	}{
		{"missing", "", "project.html missing"},
		{"checkpoint not linked", projectPage(12), "does not link code/shop/part-00/"},
		{"too few Q&As", projectPage(9, "part-00"), "has 9 Q&As, want 10 to 15"},
		{"too many Q&As", projectPage(16, "part-00"), "has 16 Q&As, want 10 to 15"},
		{"a level missing", strings.ReplaceAll(good, `data-level="experienced"`, `data-level="mid"`), "no experienced Q&A"},
		{"no short answer", strings.Replace(good, "<b>Short answer:</b> yes.", "Yes.", 1), "Q&A 1 does not open with <b>Short answer:</b>"},
		{"no level", strings.Replace(good, ` data-level="fresher"`, "", 1), "Q&A 1 has no data-level"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := shopSite(t)
			addBuild(t, root, page, "part-00")
			addBuild(t, root, page2, "part-00")
			if tc.page == "" {
				if err := os.Remove(filepath.Join(root, "project.html")); err != nil {
					t.Fatal(err)
				}
			} else {
				write(t, root, "project.html", tc.page)
			}
			wantProblem(t, Check(root, CheckOptions{}), tc.want)
		})
	}
}

func TestProjectPageOnlyWithCheckpoints(t *testing.T) {
	if probs := Check(site(t), CheckOptions{}); len(probs) != 0 {
		t.Fatalf("a site with no shop needs no project page, got %+v", probs)
	}
}
