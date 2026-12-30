package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	reProjectQA       = regexp.MustCompile(`(?s)<details class="qa"([^>]*)>(.*?)</details>`)
	reAnswerP1 = regexp.MustCompile(`(?s)<div class="answer">\s*<p>(.*?)</p>`)
)

// project checks project.html, the shop's showcase page: it must exist once
// the shop has checkpoints, link every one of them, and hold 10 to 15
// interview Q&As covering all three levels, each opening with a short answer.
func (c *checker) project(checkpoints []string) {
	const rel = "project.html"
	if len(checkpoints) == 0 {
		return
	}
	if _, err := os.Stat(filepath.Join(c.root, rel)); err != nil {
		c.add(rel, "project.html missing: the shop has checkpoints to show")
		return
	}
	src := c.read(rel)
	for _, n := range checkpoints {
		if !strings.Contains(src, `href="code/shop/`+n+`/"`) {
			c.add(rel, "project.html does not link code/shop/%s/", n)
		}
	}
	qas := reProjectQA.FindAllStringSubmatch(src, -1)
	if len(qas) < 10 || len(qas) > 15 {
		c.add(rel, "project.html has %d Q&As, want 10 to 15", len(qas))
	}
	seen := map[string]bool{}
	for i, m := range qas {
		lv := attr(m[1], "data-level")
		if lv == "" {
			c.add(rel, "Q&A %d has no data-level", i+1)
		}
		seen[lv] = true
		p := reAnswerP1.FindStringSubmatch(m[2])
		if p == nil || !strings.HasPrefix(strings.TrimSpace(p[1]), "<b>Short answer:</b>") {
			c.add(rel, "Q&A %d does not open with <b>Short answer:</b>", i+1)
		}
	}
	for _, lv := range []string{"fresher", "mid", "experienced"} {
		if len(qas) > 0 && !seen[lv] {
			c.add(rel, "project.html has no %s Q&A", lv)
		}
	}
}
