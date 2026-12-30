package main

import (
	"bytes"
	"fmt"
	"html"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Problem is one issue found in the site.
type Problem struct{ File, Msg string }

func (p Problem) String() string { return p.File + ": " + p.Msg }

// CheckOptions controls the slower checks.
type CheckOptions struct {
	RunCode bool // run every data-run program and compare its stdout
}

// RequiredSections lists the section ids every topic page has, in order.
var RequiredSections = []string{"concept", "animation", "use-case", "code", "gotchas", "build", "interview", "recap"}

var levels = []string{"fresher", "mid", "experienced"}

// skipDirs are never scanned for site HTML or JS.
var skipDirs = map[string]bool{"code": true, "tools": true, "docs": true, "tests": true, "node_modules": true, ".superpowers": true, ".git": true}

var (
	reNavTopic = regexp.MustCompile(`slug:\s*"([^"]+)"[^}]*ready:\s*(true|false)`)
	reSlug     = regexp.MustCompile(`<body[^>]*\bdata-slug="([^"]*)"`)
	reSection  = regexp.MustCompile(`<section\b[^>]*\bid="([^"]+)"`)
	reQA       = regexp.MustCompile(`<details\b([^>]*\bclass="qa"[^>]*)>`)
	reLink     = regexp.MustCompile(`\s(?:href|src)="([^"]*)"`)
	reFigure   = regexp.MustCompile(`(?s)<figure\b([^>]*\bclass="code"[^>]*)>(.*?)</figure>`)
	reCode     = regexp.MustCompile(`(?s)<code\b[^>]*>(.*?)</code>`)
	reOutput   = regexp.MustCompile(`(?s)<pre\b([^>]*\bclass="output"[^>]*)>(.*?)</pre>`)
	reTag      = regexp.MustCompile(`<[^>]+>`)
	reScript   = regexp.MustCompile(`(?s)<script\b([^>]*)>(.*?)</script>`)
	reJSImport = regexp.MustCompile(`(?m)^\s*import\s|\bimport\s*\(`)
)

// attr returns the value of name="..." inside an attribute string.
func attr(attrs, name string) string {
	m := regexp.MustCompile(`(?:^|\s)` + regexp.QuoteMeta(name) + `="([^"]*)"`).FindStringSubmatch(attrs)
	if m == nil {
		return ""
	}
	return m[1]
}

// text strips tags and unescapes entities.
func text(s string) string { return html.UnescapeString(reTag.ReplaceAllString(s, "")) }

// Check validates the site rooted at root.
func Check(root string, opts CheckOptions) []Problem {
	c := &checker{root: root, opts: opts}
	c.nav()
	c.computeBuildRequired()
	for _, f := range c.htmlFiles() {
		c.links(f)
		c.forbiddenHTML(f)
		if isTopic(f) {
			c.topic(f)
		}
		if f == "practice.html" {
			c.codeFigures(f, c.read(f))
		}
	}
	c.forbiddenJS()
	c.interviewData()
	c.practice()
	c.shop()
	return c.probs
}

type checker struct {
	root          string
	opts          CheckOptions
	probs         []Problem
	buildRequired map[string]bool // topics that must have a build section
}

func (c *checker) add(file, format string, args ...any) {
	c.probs = append(c.probs, Problem{filepath.ToSlash(file), fmt.Sprintf(format, args...)})
}

func (c *checker) read(rel string) string {
	b, err := os.ReadFile(filepath.Join(c.root, rel))
	if err != nil {
		c.add(rel, "cannot read: %v", err)
	}
	return string(b)
}

func isTopic(rel string) bool {
	return filepath.Dir(rel) == "topics" && !strings.HasPrefix(filepath.Base(rel), "_")
}

// htmlFiles returns every site .html file, relative to root.
func (c *checker) htmlFiles() []string {
	var out []string
	filepath.WalkDir(c.root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(c.root, p)
		if d.IsDir() && skipDirs[rel] {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(p, ".html") {
			out = append(out, rel)
		}
		return nil
	})
	return out
}

func (c *checker) nav() {
	const navFile = "assets/js/nav-data.js"
	src := c.read(navFile)
	ready := map[string]bool{}
	for _, m := range reNavTopic.FindAllStringSubmatch(src, -1) {
		ready[m[1]] = m[2] == "true"
		if m[2] == "true" {
			if _, err := os.Stat(filepath.Join(c.root, "topics", m[1]+".html")); err != nil {
				c.add(navFile, "missing page topics/%s.html for ready topic", m[1])
			}
		}
	}
	matches, _ := filepath.Glob(filepath.Join(c.root, "topics", "*.html"))
	for _, p := range matches {
		slug := strings.TrimSuffix(filepath.Base(p), ".html")
		if strings.HasPrefix(slug, "_") {
			continue
		}
		if !ready[slug] {
			c.add("topics/"+slug+".html", "page exists but topic is not ready (or absent) in nav-data.js")
		}
	}
}

func (c *checker) topic(rel string) {
	src := c.read(rel)
	slug := strings.TrimSuffix(filepath.Base(rel), ".html")

	if m := reSlug.FindStringSubmatch(src); m == nil || m[1] != slug {
		c.add(rel, "body data-slug must be %q", slug)
	}

	// Sections: presence, then order.
	var found []string
	for _, m := range reSection.FindAllStringSubmatch(src, -1) {
		if slices.Contains(RequiredSections, m[1]) {
			found = append(found, m[1])
		}
	}
	var want []string
	for _, s := range RequiredSections {
		if slices.Contains(found, s) {
			want = append(want, s)
		} else if s == "build" && !c.buildRequired[slug] {
			continue
		} else {
			c.add(rel, "missing section %s", s)
		}
	}
	if !slices.Equal(found, want) {
		c.add(rel, "section order is %v, want %v", found, want)
	}

	// Interview questions.
	qas := reQA.FindAllStringSubmatch(src, -1)
	minQA := 10
	if slug == "01-setup" {
		minQA = 6
	}
	if len(qas) < minQA {
		c.add(rel, "has %d interview questions, need at least %d", len(qas), minQA)
	}
	seen := map[string]bool{}
	for _, m := range qas {
		lv := attr(m[1], "data-level")
		if !slices.Contains(levels, lv) {
			c.add(rel, "unknown level %q", lv)
		}
		seen[lv] = true
	}
	for _, lv := range levels {
		if !seen[lv] {
			c.add(rel, "no %s question", lv)
		}
	}

	c.codeFigures(rel, src)
	c.shopTopic(rel, slug, src)
}

func (c *checker) codeFigures(rel, src string) {
	for _, fig := range reFigure.FindAllStringSubmatch(src, -1) {
		if ds := attr(fig[1], "data-src"); ds != "" {
			file, err := os.ReadFile(filepath.Join(c.root, "code", ds))
			if err != nil {
				c.add(rel, "code file code/%s not found", ds)
			} else if cm := reCode.FindStringSubmatch(fig[2]); cm == nil {
				c.add(rel, "figure for %s has no <code>", ds)
			} else if strings.TrimRight(text(cm[1]), "\n") != strings.TrimRight(string(file), "\n") {
				c.add(rel, "code differs from code/%s", ds)
			}
		}
		// data-file: the whole file as it is at this step; a later topic in
		// the Part replaces it, so only its path is checked.
		if df := attr(fig[1], "data-file"); df != "" {
			if _, err := os.Stat(filepath.Join(c.root, "code", df)); err != nil {
				c.add(rel, "code file code/%s not found", df)
			}
		}
		if di := attr(fig[1], "data-in"); di != "" {
			if cm := reCode.FindStringSubmatch(fig[2]); cm != nil {
				c.dataIn(rel, di, text(cm[1]))
			}
		}
		if !c.opts.RunCode {
			continue
		}
		for _, out := range reOutput.FindAllStringSubmatch(fig[2], -1) {
			if attr(out[1], "data-output") == "illustrative" {
				continue
			}
			run, got, ok, err := c.programOutput(out[1])
			if !ok {
				continue
			}
			if err != nil {
				c.add(rel, "go run/test %s failed: %v", run, err)
				continue
			}
			if strings.TrimRight(got, " \t\n") != strings.TrimRight(html.UnescapeString(out[2]), " \t\n") {
				c.add(rel, "output differs for %s:\n--- page\n%s\n--- real\n%s", run, html.UnescapeString(out[2]), got)
			}
		}
	}
}

// goRun runs the program in code/<pkg> from its own directory, so packages
// inside a nested module (code/ext/...) use that module.
func (c *checker) goRun(pkg string) (string, error) {
	return c.goCmd(pkg, "run", ".")
}

// goTest runs the tests of code/<pkg> verbosely and normalizes the output.
func (c *checker) goTest(pkg, run string) (string, error) {
	args := []string{"test", "-count=1", "-v"}
	if run != "" {
		args = append(args, "-run", "^("+run+")$")
	}
	out, err := c.goCmd(pkg, append(args, ".")...)
	if err != nil {
		return "", err
	}
	return normalizeTest(out), nil
}

func (c *checker) goCmd(pkg string, args ...string) (string, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = filepath.Join(c.root, "code", filepath.FromSlash(pkg))
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%v: %s%s", err, stderr.String(), stdout.String())
	}
	return stdout.String(), nil
}

// programOutput runs whichever of data-run / data-test the output block names.
// It returns ok=false when the block names neither.
func (c *checker) programOutput(attrs string) (pkg, out string, ok bool, err error) {
	if pkg = attr(attrs, "data-run"); pkg != "" {
		out, err = c.goRun(pkg)
		return pkg, out, true, err
	}
	if pkg = attr(attrs, "data-test"); pkg != "" {
		out, err = c.goTest(pkg, attr(attrs, "data-test-run"))
		return pkg, out, true, err
	}
	return "", "", false, nil
}

var (
	reTestDur = regexp.MustCompile(`(?m)^(\s*--- (?:PASS|FAIL|SKIP): .*?) \(\d+(?:\.\d+)?s\)$`)
	reTestOK  = regexp.MustCompile(`(?m)^(ok  \t\S+)\t\S+$`)
)

// normalizeTest removes only timing from go test output: durations on
// "--- PASS/FAIL/SKIP" lines and the elapsed time on the final "ok" line.
func normalizeTest(out string) string {
	out = reTestDur.ReplaceAllString(out, "$1")
	return reTestOK.ReplaceAllString(out, "$1")
}

func (c *checker) links(rel string) {
	src := c.read(rel)
	for _, m := range reLink.FindAllStringSubmatch(src, -1) {
		u := html.UnescapeString(m[1])
		if u == "" || strings.HasPrefix(u, "#") || strings.Contains(u, ":") {
			continue // fragments and absolute URLs (http:, mailto:, data:)
		}
		u, _, _ = strings.Cut(u, "#")
		u, _, _ = strings.Cut(u, "?")
		target := filepath.Join(c.root, filepath.Dir(rel), filepath.FromSlash(u))
		if strings.HasPrefix(u, "/") {
			target = "" // absolute paths do not work over file://
		}
		if _, err := os.Stat(target); target == "" || err != nil {
			c.add(rel, "broken link %q", m[1])
		}
	}
}

const fileMsg = "breaks over file:// (%s)"

func (c *checker) forbiddenHTML(rel string) {
	for _, m := range reScript.FindAllStringSubmatch(c.read(rel), -1) {
		if attr(m[1], "type") == "module" {
			c.add(rel, fileMsg, `<script type="module">`)
		}
		c.forbiddenCode(rel, m[2])
	}
}

func (c *checker) forbiddenJS() {
	dir := filepath.Join(c.root, "assets", "js")
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".js") || d.Name() == "search-index.js" || d.Name() == "interview-data.js" { // generated data, not code
			return nil
		}
		rel, _ := filepath.Rel(c.root, p)
		c.forbiddenCode(rel, c.read(rel))
		return nil
	})
}

func (c *checker) forbiddenCode(rel, js string) {
	if strings.Contains(js, "fetch(") {
		c.add(rel, fileMsg, "fetch()")
	}
	if reJSImport.MatchString(js) {
		c.add(rel, fileMsg, "import")
	}
}

// practice checks that every exercise's tests exist, byte for byte, beside its
// starter in code/practice: the learner runs exactly the tests the solution passed.
func (c *checker) practice() {
	dirs, _ := filepath.Glob(filepath.Join(c.root, "code", "exercises", "ex*"))
	for _, dir := range dirs {
		tests, _ := filepath.Glob(filepath.Join(dir, "*_test.go"))
		for _, sol := range tests {
			rel, _ := filepath.Rel(filepath.Join(c.root, "code", "exercises"), sol)
			solRel := filepath.ToSlash(filepath.Join("code", "exercises", rel))
			starterRel := filepath.ToSlash(filepath.Join("code", "practice", rel))
			want, err1 := os.ReadFile(sol)
			got, err2 := os.ReadFile(filepath.Join(c.root, starterRel))
			switch {
			case err1 != nil:
				c.add(solRel, "cannot read: %v", err1)
			case err2 != nil:
				c.add(starterRel, "missing %s (every exercise needs a starter with the same tests)", starterRel)
			case string(got) != string(want):
				c.add(starterRel, "%s differs from %s: copy the test file to both places", starterRel, solRel)
			}
		}
	}
}
