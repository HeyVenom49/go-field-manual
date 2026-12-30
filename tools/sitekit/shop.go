package main

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The shop (dukaan) checks: every topic up to the last one that has a
// "Build the shop" section must have one, plus memory hooks; each build
// section names its Part's checkpoint in code/shop; snippets shown with
// data-in must appear in order in their checkpoint file; tests carry from
// one checkpoint to the next.

const shopModule = "github.com/you/dukaan"

var (
	reKicker     = regexp.MustCompile(`<p class="kicker">([^<]*)</p>`)
	rePartKicker = regexp.MustCompile(`^Part (\d+)(B?),`)
	reBuild      = regexp.MustCompile(`(?s)<section\b[^>]*\bid="build"[^>]*>(.*?)</section>`)
	reHook       = regexp.MustCompile(`(?s)<aside\b[^>]*\bclass="hook"[^>]*>(.*?)</aside>`)
	reCkName     = regexp.MustCompile(`code/shop/(part-\d\d[b]?)`)
	reModule     = regexp.MustCompile(`(?m)^module\s+(\S+)`)
	reCheckpoint = regexp.MustCompile(`^part-(\d\d)(b?)$`)
)

// checkpointFor maps a topic kicker ("Part 1B, topic 56") to its
// checkpoint directory name ("part-01b").
func checkpointFor(kicker string) (string, bool) {
	m := rePartKicker.FindStringSubmatch(strings.TrimSpace(kicker))
	if m == nil {
		return "", false
	}
	n, _ := strconv.Atoi(m[1])
	return "part-" + leftPad(n) + strings.ToLower(m[2]), true
}

func leftPad(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// sortCheckpoints puts checkpoint names in guide order: part-01 before
// part-01b before part-02.
func sortCheckpoints(names []string) []string {
	out := slices.Clone(names)
	key := func(s string) int {
		m := reCheckpoint.FindStringSubmatch(s)
		if m == nil {
			return 1 << 30
		}
		n, _ := strconv.Atoi(m[1])
		k := n * 2
		if m[2] == "b" {
			k++
		}
		return k
	}
	slices.SortFunc(out, func(a, b string) int { return key(a) - key(b) })
	return out
}

// navOrder returns topic slugs in the order nav-data.js lists them.
func (c *checker) navOrder() []string {
	b, _ := os.ReadFile(filepath.Join(c.root, "assets/js/nav-data.js"))
	var out []string
	for _, m := range reNavTopic.FindAllStringSubmatch(string(b), -1) {
		out = append(out, m[1])
	}
	return out
}

// computeBuildRequired marks every topic at or before the last topic (in
// guide order) whose page already has a build section.
func (c *checker) computeBuildRequired() {
	order := c.navOrder()
	last := -1
	for i, slug := range order {
		b, err := os.ReadFile(filepath.Join(c.root, "topics", slug+".html"))
		if err == nil && reBuild.Match(b) {
			last = i
		}
	}
	c.buildRequired = map[string]bool{}
	for i := 0; i <= last; i++ {
		c.buildRequired[order[i]] = true
	}
}

// shopTopic checks one topic's hooks and build section.
func (c *checker) shopTopic(rel, slug, src string) {
	if !c.buildRequired[slug] {
		return
	}
	hooks := reHook.FindAllStringSubmatch(src, -1)
	if len(hooks) < 2 {
		c.add(rel, "has %d memory hooks, need at least 2", len(hooks))
	}
	for _, h := range hooks {
		if !strings.Contains(h[1], "<b>Remember:</b>") {
			c.add(rel, "memory hook without a Remember line")
		}
	}
	bm := reBuild.FindStringSubmatch(src)
	if bm == nil {
		return // reported as a missing section
	}
	body := bm[1]
	want := ""
	if km := reKicker.FindStringSubmatch(src); km != nil {
		want, _ = checkpointFor(km[1])
	}
	names := reCkName.FindAllStringSubmatch(body, -1)
	if len(names) == 0 {
		c.add(rel, "build section names no checkpoint")
	}
	for _, n := range names {
		if want != "" && n[1] != want {
			c.add(rel, "build section names code/shop/%s, want code/shop/%s", n[1], want)
			break
		}
	}
	if want != "" {
		if _, err := os.Stat(filepath.Join(c.root, "code/shop", want)); err != nil {
			c.add(rel, "checkpoint code/shop/%s not found", want)
		}
	}
	hasFig := false
	for _, f := range reFigure.FindAllStringSubmatch(body, -1) {
		if strings.HasPrefix(attr(f[1], "data-src"), "shop/") || strings.HasPrefix(attr(f[1], "data-in"), "shop/") || strings.HasPrefix(attr(f[1], "data-file"), "shop/") {
			hasFig = true
		}
	}
	if !hasFig {
		c.add(rel, "build section has no shop code figure")
	}
}

// dataIn checks that the snippet's lines appear, in order, in code/<path>.
// Blank lines and lines that are exactly "// ..." or "..." are skipped.
var reChangesLater = regexp.MustCompile(`//\s*changes in Topic \d+\b`)

func (c *checker) dataIn(rel, path, snippet string) {
	b, err := os.ReadFile(filepath.Join(c.root, "code", path))
	if err != nil {
		c.add(rel, "code file code/%s not found", path)
		return
	}
	var file []string
	for _, l := range strings.Split(string(b), "\n") {
		file = append(file, strings.TrimSpace(l))
	}
	i := 0
	for _, l := range strings.Split(snippet, "\n") {
		l = strings.TrimSpace(l)
		// A line a later topic in the same Part replaces is marked
		// "// changes in Topic NN"; it isn't in the finished checkpoint.
		if l == "" || l == "// ..." || l == "..." || reChangesLater.MatchString(l) {
			continue
		}
		for i < len(file) && file[i] != l {
			i++
		}
		if i == len(file) {
			c.add(rel, "data-in %s: line %q not found in order", path, l)
			return
		}
		i++
	}
}

// shop checks the checkpoints themselves.
func (c *checker) shop() {
	dir := filepath.Join(c.root, "code/shop")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() && reCheckpoint.MatchString(e.Name()) {
			names = append(names, e.Name())
		}
	}
	names = sortCheckpoints(names)
	c.project(names)
	replaced := map[string]bool{}
	if b, err := os.ReadFile(filepath.Join(dir, "replaced.txt")); err == nil {
		sc := bufio.NewScanner(strings.NewReader(string(b)))
		for sc.Scan() {
			l := strings.TrimSpace(sc.Text())
			if l == "" || strings.HasPrefix(l, "#") {
				continue
			}
			replaced[strings.Join(strings.Fields(l), " ")] = true
		}
	}
	for i, n := range names {
		gomod := filepath.Join("code/shop", n, "go.mod")
		b, err := os.ReadFile(filepath.Join(c.root, gomod))
		if err != nil {
			c.add(gomod, "checkpoint %s has no go.mod", n)
		} else if m := reModule.FindSubmatch(b); m == nil || string(m[1]) != shopModule {
			c.add(gomod, "go.mod module must be %s", shopModule)
		}
		if i == 0 {
			continue
		}
		prev := names[i-1]
		for _, t := range c.testFiles(prev) {
			if _, err := os.Stat(filepath.Join(dir, n, t)); err == nil || replaced[n+" "+t] {
				continue
			}
			c.add("code/shop/"+n, "%s: test file %s from %s missing (list it in code/shop/replaced.txt if replaced on purpose)", n, t, prev)
		}
	}
}

// testFiles lists *_test.go files in a checkpoint, relative to it.
func (c *checker) testFiles(name string) []string {
	base := filepath.Join(c.root, "code/shop", name)
	var out []string
	filepath.WalkDir(base, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, "_test.go") {
			r, _ := filepath.Rel(base, p)
			out = append(out, filepath.ToSlash(r))
		}
		return nil
	})
	return out
}
