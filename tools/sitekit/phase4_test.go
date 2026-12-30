package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// addFigure inserts an extra code figure into the demo page, just before </main>.
func addFigure(t *testing.T, root, fig string) {
	t.Helper()
	edit(t, root, page, "</main>", fig+"\n</main>")
}

const adderSrc = `package adder

func Add(a, b int) int { return a + b }
`

const adderTest = `package adder

import "testing"

func TestAdd(t *testing.T) {
	for _, c := range []struct {
		name       string
		a, b, want int
	}{{"small", 1, 2, 3}, {"big", 1000, 2000, 3000}} {
		t.Run(c.name, func(t *testing.T) {
			if got := Add(c.a, c.b); got != c.want {
				t.Fatalf("Add(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
			}
		})
	}
}
`

const adderFigure = `<figure class="code" data-src="01-demo/adder/adder_test.go"><pre><code class="language-go"></code></pre>` +
	`<pre class="output" data-test="01-demo/adder"></pre></figure>`

func adderSite(t *testing.T) string {
	root := site(t)
	write(t, root, "code/01-demo/adder/adder.go", adderSrc)
	write(t, root, "code/01-demo/adder/adder_test.go", adderTest)
	addFigure(t, root, adderFigure)
	return root
}

func TestEmbedRunsNestedModulePackage(t *testing.T) {
	root := site(t)
	write(t, root, "code/ext/go.mod", "module demo/ext\n\ngo 1.27\n")
	write(t, root, "code/ext/hello/main.go", "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"from ext\") }\n")
	addFigure(t, root, `<figure class="code" data-src="ext/hello/main.go"><pre><code class="language-go"></code></pre>`+
		`<pre class="output" data-run="ext/hello"></pre></figure>`)

	if _, err := Embed(root); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(root, page))
	if !strings.Contains(string(got), `data-run="ext/hello">from ext</pre>`) {
		t.Fatalf("nested-module output not embedded:\n%s", got)
	}
}

func TestEmbedTestOutput(t *testing.T) {
	root := adderSite(t)
	if _, err := Embed(root); err != nil {
		t.Fatal(err)
	}
	want := "=== RUN   TestAdd\n=== RUN   TestAdd/small\n=== RUN   TestAdd/big\n" +
		"--- PASS: TestAdd\n    --- PASS: TestAdd/small\n    --- PASS: TestAdd/big\n" +
		"PASS\nok  \tdemo/01-demo/adder"
	got, _ := os.ReadFile(filepath.Join(root, page))
	if !strings.Contains(string(got), `data-test="01-demo/adder">`+want+`</pre>`) {
		t.Fatalf("test output not embedded as expected; page:\n%s", got)
	}
	if probs := Check(root, CheckOptions{RunCode: true}); len(probs) != 0 {
		t.Fatalf("after embed want no problems, got %+v", probs)
	}
}

func TestEmbedFailsOnFailingTest(t *testing.T) {
	root := adderSite(t)
	write(t, root, "code/01-demo/adder/adder.go", "package adder\n\nfunc Add(a, b int) int { return a - b }\n")
	_, err := Embed(root)
	if err == nil || !strings.Contains(err.Error(), "01-demo/adder") {
		t.Fatalf("want error naming the failing package, got %v", err)
	}
}

func TestCheckFlagsStaleTestOutput(t *testing.T) {
	root := adderSite(t)
	if _, err := Embed(root); err != nil {
		t.Fatal(err)
	}
	edit(t, root, page, "--- PASS: TestAdd\n", "--- PASS: TestAdd (stale)\n")
	wantProblem(t, Check(root, CheckOptions{RunCode: true}), "output differs for 01-demo/adder")
}

func TestNormalizeTestKeepsFailLines(t *testing.T) {
	in := "--- FAIL: TestX (0.01s)\n    x_test.go:9: boom\nFAIL\nFAIL\tdemo/x\t0.123s\n"
	want := "--- FAIL: TestX\n    x_test.go:9: boom\nFAIL\nFAIL\tdemo/x\t0.123s\n"
	if got := normalizeTest(in); got != want {
		t.Fatalf("normalizeTest:\n got %q\nwant %q", got, want)
	}
	if got := normalizeTest("ok  \tdemo/x\t0.5s\n"); got != "ok  \tdemo/x\n" {
		t.Fatalf("ok line: got %q", got)
	}
}

// Non-Go sources (SQL migrations, .proto files) are embedded too, and escaped.
func TestEmbedFillsNonGoCodeBlocks(t *testing.T) {
	root := site(t)
	write(t, root, "code/01-demo/schema.sql", "SELECT 1 WHERE 2 > 1;\n")
	addFigure(t, root, `<figure class="code" data-src="01-demo/schema.sql"><pre><code class="language-sql"></code></pre></figure>`)

	if _, err := Embed(root); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(root, page))
	if !strings.Contains(string(got), `<code class="language-sql">SELECT 1 WHERE 2 &gt; 1;`) {
		t.Fatalf("sql source not embedded:\n%s", got)
	}
	if probs := Check(root, CheckOptions{}); len(probs) != 0 {
		t.Fatalf("check after embed: %v", probs)
	}
}
