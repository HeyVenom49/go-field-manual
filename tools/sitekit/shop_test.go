package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	hook       = `<aside class="hook"><p>Picture.</p><p><b>Remember:</b> line.</p></aside>`
	twoHooks   = hook + hook
	page2      = "topics/02-next.html"
	shopGoMod  = "module github.com/you/dukaan\n\ngo 1.27\n"
	shopMainGo = "package main\n\nfunc main() {}\n"
)

// shopSite is the good fixture with a second ready topic (02-next), a
// kicker on both pages, and a part-00 checkpoint.
func shopSite(t *testing.T) string {
	t.Helper()
	root := site(t)
	write(t, root, "assets/js/nav-data.js", `window.GUIDE_NAV = [
  { part: "Part 0", phase: 1, topics: [
    { n: 1, slug: "01-demo", title: "Demo", ready: true },
    { n: 2, slug: "02-next", title: "Next", ready: true }
  ] }
];
`)
	edit(t, root, page, `<header><h1>Demo</h1></header>`, `<header><p class="kicker">Part 0, topic 1</p><h1>Demo</h1></header>`)
	b, err := os.ReadFile(filepath.Join(root, page))
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Replace(string(b), `data-slug="01-demo"`, `data-slug="02-next"`, 1)
	s = strings.Replace(s, "Part 0, topic 1", "Part 0, topic 2", 1)
	write(t, root, page2, s)
	write(t, root, "code/shop/part-00/go.mod", shopGoMod)
	write(t, root, "code/shop/part-00/cmd/dukaan/main.go", shopMainGo)
	write(t, root, "project.html", projectPage(12, "part-00"))
	return root
}

func buildSection(part string) string {
	return `<section id="build"><h2>Build the shop</h2>` +
		`<figure class="code" data-src="shop/` + part + `/cmd/dukaan/main.go"><pre><code class="language-go">` + shopMainGo + `</code></pre></figure>` +
		`<p class="build-stuck">Stuck? Compare with <code>code/shop/` + part + `</code>.</p></section>`
}

// addBuild gives rel a build section (before Interview) and two hooks.
func addBuild(t *testing.T, root, rel, part string) {
	t.Helper()
	edit(t, root, rel, `<section id="interview">`, buildSection(part)+`<section id="interview">`)
	edit(t, root, rel, `<section id="use-case">`, twoHooks+`<section id="use-case">`)
}

func TestCheckpointFor(t *testing.T) {
	cases := map[string]string{
		"Part 0, topic 1":   "part-00",
		"Part 1B, topic 56": "part-01b",
		"Part 7, topic 34":  "part-07",
		"Part 10, topic 53": "part-10",
	}
	for kicker, want := range cases {
		if got, ok := checkpointFor(kicker); !ok || got != want {
			t.Errorf("checkpointFor(%q) = %q, %v; want %q", kicker, got, ok, want)
		}
	}
	if _, ok := checkpointFor("Topic 3"); ok {
		t.Error(`checkpointFor("Topic 3") ok, want false`)
	}
}

func TestShopFixtureClean(t *testing.T) {
	root := shopSite(t)
	addBuild(t, root, page, "part-00")
	addBuild(t, root, page2, "part-00")
	if probs := Check(root, CheckOptions{}); len(probs) != 0 {
		t.Fatalf("want no problems, got %+v", probs)
	}
}

func TestBuildRequiredBeforeLastBuilt(t *testing.T) {
	root := shopSite(t)
	if probs := Check(root, CheckOptions{}); len(probs) != 0 {
		t.Fatalf("no build anywhere: want no problems, got %+v", probs)
	}
	addBuild(t, root, page2, "part-00")
	probs := Check(root, CheckOptions{})
	if len(probs) != 2 || !strings.Contains(probs[0].Msg+probs[1].Msg, "missing section build") ||
		!strings.Contains(probs[0].Msg+probs[1].Msg, "has 0 memory hooks, need at least 2") {
		t.Fatalf("want missing build + hooks on 01-demo, got %+v", probs)
	}
}

func TestBuildOnlyFirstIsFine(t *testing.T) {
	root := shopSite(t)
	addBuild(t, root, page, "part-00")
	if probs := Check(root, CheckOptions{}); len(probs) != 0 {
		t.Fatalf("later topic without build is fine, got %+v", probs)
	}
}

func TestBuildSectionOrder(t *testing.T) {
	root := shopSite(t)
	edit(t, root, page, `<section id="recap">`, buildSection("part-00")+`<section id="recap">`)
	edit(t, root, page, `<section id="use-case">`, twoHooks+`<section id="use-case">`)
	wantProblem(t, Check(root, CheckOptions{}), "section order is")
}

func TestHooksRequired(t *testing.T) {
	root := shopSite(t)
	addBuild(t, root, page, "part-00")
	edit(t, root, page, twoHooks, hook)
	wantProblem(t, Check(root, CheckOptions{}), "has 1 memory hooks, need at least 2")

	root = shopSite(t)
	addBuild(t, root, page, "part-00")
	edit(t, root, page, twoHooks, hook+`<aside class="hook"><p>No line.</p></aside>`)
	wantProblem(t, Check(root, CheckOptions{}), "memory hook without a Remember line")
}

func TestBuildNamesCheckpoint(t *testing.T) {
	root := shopSite(t)
	addBuild(t, root, page, "part-00")
	edit(t, root, page, `Stuck? Compare with <code>code/shop/part-00</code>.`, `Stuck?`)
	wantProblem(t, Check(root, CheckOptions{}), "build section names no checkpoint")

	root = shopSite(t)
	write(t, root, "code/shop/part-07/go.mod", shopGoMod)
	write(t, root, "code/shop/part-07/cmd/dukaan/main.go", shopMainGo)
	write(t, root, "project.html", projectPage(12, "part-00", "part-07"))
	addBuild(t, root, page, "part-07")
	wantProblem(t, Check(root, CheckOptions{}), "build section names code/shop/part-07, want code/shop/part-00")

	root = shopSite(t)
	addBuild(t, root, page, "part-00")
	if err := os.RemoveAll(filepath.Join(root, "code/shop/part-00")); err != nil {
		t.Fatal(err)
	}
	probs := Check(root, CheckOptions{})
	found := false
	for _, p := range probs {
		found = found || strings.Contains(p.Msg, "checkpoint code/shop/part-00 not found")
	}
	if !found {
		t.Fatalf("want checkpoint not found, got %+v", probs)
	}
}

func TestBuildNeedsShopFigure(t *testing.T) {
	root := shopSite(t)
	addBuild(t, root, page, "part-00")
	edit(t, root, page, `data-src="shop/part-00/cmd/dukaan/main.go"`, `data-src="01-demo/hello/main.go"`)
	// The figure now holds the wrong code too; only count the shop problem.
	probs := Check(root, CheckOptions{})
	found := false
	for _, p := range probs {
		found = found || strings.Contains(p.Msg, "build section has no shop code figure")
	}
	if !found {
		t.Fatalf("want shop figure problem, got %+v", probs)
	}
}

func TestDataInSubsequence(t *testing.T) {
	root := shopSite(t)
	write(t, root, "code/shop/part-00/notes.txt", "a\nb\nc\nd\n")
	fig := func(body string) string {
		return `<figure class="code" data-in="shop/part-00/notes.txt"><pre><code>` + body + `</code></pre></figure>`
	}
	edit(t, root, page, `<section id="gotchas">`, fig("a\n// ...\n  c\n")+`<section id="gotchas">`)
	if probs := Check(root, CheckOptions{}); len(probs) != 0 {
		t.Fatalf("in-order snippet: want no problems, got %+v", probs)
	}
	edit(t, root, page, fig("a\n// ...\n  c\n"), fig("c\na\n"))
	wantProblem(t, Check(root, CheckOptions{}), `data-in shop/part-00/notes.txt: line "a" not found in order`)
}

func TestDataTestRun(t *testing.T) {
	root := shopSite(t)
	write(t, root, "code/shop/part-00/pick/pick_test.go",
		"package pick\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {}\n\nfunc TestY(t *testing.T) {}\n")
	c := &checker{root: root}
	_, out, ok, err := c.programOutput(` class="output" data-test="shop/part-00/pick" data-test-run="TestX"`)
	if !ok || err != nil {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	if !strings.Contains(out, "TestX") || strings.Contains(out, "TestY") {
		t.Fatalf("want only TestX in output, got:\n%s", out)
	}
}

func TestTestsCarryForward(t *testing.T) {
	root := shopSite(t)
	write(t, root, "code/shop/part-00/a_test.go", "package main\n")
	write(t, root, "code/shop/part-01/go.mod", shopGoMod)
	write(t, root, "project.html", projectPage(12, "part-00", "part-01"))
	wantProblem(t, Check(root, CheckOptions{}),
		"part-01: test file a_test.go from part-00 missing (list it in code/shop/replaced.txt if replaced on purpose)")
	write(t, root, "code/shop/replaced.txt", "# replaced on purpose\npart-01 a_test.go\n")
	if probs := Check(root, CheckOptions{}); len(probs) != 0 {
		t.Fatalf("listed as replaced: want no problems, got %+v", probs)
	}
}

func TestCheckpointOrder(t *testing.T) {
	got := sortCheckpoints([]string{"part-10", "part-02", "part-01b", "part-00", "part-01"})
	want := "part-00 part-01 part-01b part-02 part-10"
	if strings.Join(got, " ") != want {
		t.Fatalf("got %v, want %s", got, want)
	}
}

func TestCheckpointModulePath(t *testing.T) {
	root := shopSite(t)
	write(t, root, "code/shop/part-00/go.mod", "module dukaan\n\ngo 1.27\n")
	wantProblem(t, Check(root, CheckOptions{}), "go.mod module must be github.com/you/dukaan")
}

func TestDataInChangesMarker(t *testing.T) {
	root := shopSite(t)
	write(t, root, "code/shop/part-00/notes.txt", "a\nb2\nc\n")
	fig := func(body string) string {
		return `<figure class="code" data-in="shop/part-00/notes.txt"><pre><code>` + body + `</code></pre></figure>`
	}
	// "b" was replaced later in the Part; the page marks it.
	edit(t, root, page, `<section id="gotchas">`, fig("a\nb // changes in Topic 38\nc\n")+`<section id="gotchas">`)
	if probs := Check(root, CheckOptions{}); len(probs) != 0 {
		t.Fatalf("marked line: want no problems, got %+v", probs)
	}
	edit(t, root, page, "b // changes in Topic 38", "b")
	wantProblem(t, Check(root, CheckOptions{}), `data-in shop/part-00/notes.txt: line "b" not found in order`)
}

func TestDataFileMustExist(t *testing.T) {
	root := shopSite(t)
	write(t, root, "code/shop/part-00/first.go", "package main\n")
	fig := func(p string) string {
		return `<figure class="code" data-file="shop/part-00/` + p + `"><pre><code>package main // first version</code></pre></figure>`
	}
	edit(t, root, page, `<section id="gotchas">`, fig("first.go")+`<section id="gotchas">`)
	if probs := Check(root, CheckOptions{}); len(probs) != 0 {
		t.Fatalf("data-file of an existing file: want no problems (content isn't compared), got %+v", probs)
	}
	edit(t, root, page, fig("first.go"), fig("frist.go"))
	wantProblem(t, Check(root, CheckOptions{}), "code file code/shop/part-00/frist.go not found")
}
