package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// site copies testdata/good into a temp dir so a test can mutate it.
func site(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	if err := os.CopyFS(dst, os.DirFS("testdata/good")); err != nil {
		t.Fatal(err)
	}
	return dst
}

// edit replaces old with new (exactly once) in root/rel.
func edit(t *testing.T, root, rel, old, new string) {
	t.Helper()
	p := filepath.Join(root, rel)
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if strings.Count(s, old) != 1 {
		t.Fatalf("%s: %q occurs %d times", rel, old, strings.Count(s, old))
	}
	if err := os.WriteFile(p, []byte(strings.Replace(s, old, new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// wantProblem asserts exactly one problem whose message contains substr.
func wantProblem(t *testing.T, probs []Problem, substr string) {
	t.Helper()
	if len(probs) != 1 || !strings.Contains(probs[0].Msg, substr) {
		t.Fatalf("want one problem containing %q, got %+v", substr, probs)
	}
}

const page = "topics/01-demo.html"

func TestCheckGoodSite(t *testing.T) {
	if probs := Check(site(t), CheckOptions{RunCode: true}); len(probs) != 0 {
		t.Fatalf("want no problems, got %+v", probs)
	}
}

func TestCheckMissingSection(t *testing.T) {
	root := site(t)
	edit(t, root, page, `<section id="gotchas"><h2>Gotchas</h2></section>`, "")
	wantProblem(t, Check(root, CheckOptions{}), "missing section gotchas")
}

func TestCheckSectionOrder(t *testing.T) {
	root := site(t)
	edit(t, root, page, `<section id="recap"><h2>Recap</h2></section>`, "")
	edit(t, root, page, `<section id="interview">`, `<section id="recap"><h2>Recap</h2></section><section id="interview">`)
	wantProblem(t, Check(root, CheckOptions{}), "section order")
}

func TestCheckQACount(t *testing.T) {
	root := site(t)
	b, _ := os.ReadFile(filepath.Join(root, page))
	write(t, root, page, strings.Replace(string(b), fresherQA, "", 1)) // 9 left, all levels present
	wantProblem(t, Check(root, CheckOptions{}), "need at least 10")
}

const (
	fresherQA = `<details class="qa" data-level="fresher"><summary>Q fresher?</summary><div class="answer">A</div></details>`
	midQA     = `<details class="qa" data-level="mid"><summary>Q mid?</summary><div class="answer">A</div></details>`
)

func TestCheckQAMissingLevel(t *testing.T) {
	root := site(t)
	b, _ := os.ReadFile(filepath.Join(root, page))
	write(t, root, page, strings.ReplaceAll(string(b), `data-level="experienced"`, `data-level="mid"`))
	wantProblem(t, Check(root, CheckOptions{}), "no experienced question")
}

func TestCheckQABadLevel(t *testing.T) {
	root := site(t)
	b, _ := os.ReadFile(filepath.Join(root, page))
	write(t, root, page, strings.Replace(string(b), `data-level="fresher"`, `data-level="easy"`, 1))
	wantProblem(t, Check(root, CheckOptions{}), `unknown level "easy"`)
}

func TestCheckBrokenLink(t *testing.T) {
	root := site(t)
	edit(t, root, page, `<a href="#code">jump</a>`, `<a href="../topics/nope.html">x</a>`)
	wantProblem(t, Check(root, CheckOptions{}), "broken link")
}

func TestCheckCodeDrift(t *testing.T) {
	root := site(t)
	edit(t, root, "code/01-demo/hello/main.go", "hello", "hullo")
	edit(t, root, page, `<pre class="output" data-run="01-demo/hello">`, `<pre class="output" data-output="illustrative" data-run="01-demo/hello">`)
	wantProblem(t, Check(root, CheckOptions{RunCode: true}), "code differs")
}

func TestCheckOutputDrift(t *testing.T) {
	root := site(t)
	edit(t, root, page, `data-run="01-demo/hello">hello`, `data-run="01-demo/hello">hi`)
	wantProblem(t, Check(root, CheckOptions{RunCode: true}), "output differs")
}

func TestCheckIllustrativeOutputSkipped(t *testing.T) {
	root := site(t)
	edit(t, root, page, `data-run="01-demo/hello">hello`, `data-output="illustrative" data-run="01-demo/hello">hi`)
	if probs := Check(root, CheckOptions{RunCode: true}); len(probs) != 0 {
		t.Fatalf("want no problems, got %+v", probs)
	}
}

func TestCheckForbiddenFetch(t *testing.T) {
	root := site(t)
	write(t, root, "assets/js/core.js", "fetch('x.json')\n")
	wantProblem(t, Check(root, CheckOptions{}), "file://")
}

func TestCheckForbiddenModuleScript(t *testing.T) {
	root := site(t)
	edit(t, root, page, `<script src="../assets/js/nav-data.js">`, `<script type="module" src="../assets/js/nav-data.js">`)
	wantProblem(t, Check(root, CheckOptions{}), "file://")
}

func TestCheckNavMissingPage(t *testing.T) {
	root := site(t)
	edit(t, root, "assets/js/nav-data.js", `title: "Later", ready: false`, `title: "Later", ready: true`)
	wantProblem(t, Check(root, CheckOptions{}), "missing page")
}

func TestCheckPageNotReady(t *testing.T) {
	root := site(t)
	edit(t, root, "assets/js/nav-data.js", `title: "Demo", ready: true`, `title: "Demo", ready: false`)
	wantProblem(t, Check(root, CheckOptions{}), "not ready")
}

func TestCheckSlugMismatch(t *testing.T) {
	root := site(t)
	edit(t, root, page, `data-slug="01-demo"`, `data-slug="01-other"`)
	wantProblem(t, Check(root, CheckOptions{}), "data-slug")
}

func TestCheckUnderscorePagesSkipTopicRules(t *testing.T) {
	root := site(t)
	write(t, root, "topics/_sample.html", `<html><body><a href="01-demo.html">ok</a></body></html>`)
	if probs := Check(root, CheckOptions{}); len(probs) != 0 {
		t.Fatalf("want no problems, got %+v", probs)
	}
}

func TestCheckSetupTopicNeedsSix(t *testing.T) {
	root := site(t)
	// Rename the demo topic to 01-setup with 6 Q&As: allowed.
	b, _ := os.ReadFile(filepath.Join(root, page))
	s := strings.Replace(string(b), `data-slug="01-demo"`, `data-slug="01-setup"`, 1)
	for range 3 {
		s = strings.Replace(s, fresherQA, "", 1)
	}
	s = strings.Replace(s, midQA, "", 1) // 1 fresher + 2 mid + 3 experienced = 6
	os.Remove(filepath.Join(root, page))
	write(t, root, "topics/01-setup.html", s)
	edit(t, root, "assets/js/nav-data.js", `slug: "01-demo"`, `slug: "01-setup"`)
	if probs := Check(root, CheckOptions{}); len(probs) != 0 {
		t.Fatalf("want no problems, got %+v", probs)
	}
}

func TestCheckSearchIndexDataIsNotCode(t *testing.T) {
	root := site(t)
	write(t, root, "assets/js/search-index.js", `window.SEARCH_INDEX = [{"text":"What is a blank import (import _)? Use fetch(x)"}];`)
	if probs := Check(root, CheckOptions{}); len(probs) != 0 {
		t.Fatalf("want no problems, got %+v", probs)
	}
}

const exTest = "package fizzbuzz\n\nimport \"testing\"\n\nfunc TestFizzBuzz(t *testing.T) {}\n"

func TestPracticeOK(t *testing.T) {
	root := site(t)
	write(t, root, "code/exercises/ex01-fizzbuzz/fizzbuzz_test.go", exTest)
	write(t, root, "code/practice/ex01-fizzbuzz/fizzbuzz_test.go", exTest)
	for _, p := range Check(root, CheckOptions{}) {
		if strings.Contains(p.File, "practice") || strings.Contains(p.File, "exercises") {
			t.Fatalf("unexpected problem: %v", p)
		}
	}
}

func TestPracticeTestsIdentical(t *testing.T) {
	root := site(t)
	write(t, root, "code/exercises/ex01-fizzbuzz/fizzbuzz_test.go", exTest)
	write(t, root, "code/practice/ex01-fizzbuzz/fizzbuzz_test.go", exTest+" ")
	probs := Check(root, CheckOptions{})
	wantProblem(t, probs, "code/practice/ex01-fizzbuzz/fizzbuzz_test.go differs from code/exercises/ex01-fizzbuzz/fizzbuzz_test.go")
}

func TestPracticeMissingStarter(t *testing.T) {
	root := site(t)
	write(t, root, "code/exercises/ex02-swap/swap_test.go", exTest)
	probs := Check(root, CheckOptions{})
	wantProblem(t, probs, "missing code/practice/ex02-swap/swap_test.go")
}
