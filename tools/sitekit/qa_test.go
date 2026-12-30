package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const qaPage2 = `<!DOCTYPE html><html><head><title>Second · Go Field Manual</title></head>
<body data-slug="02-second"><main><h1>Second</h1>
<section id="interview">
<details class="qa" data-level="mid"><summary>Why <code>defer</code>?</summary><div class="answer">
    <p>Cleanup.</p><pre><code>defer f.Close()</code></pre><ul><li>runs last</li></ul>
  </div></details>
<details class="qa" data-level="experienced"><summary>How does it work?</summary><div class="answer"><p>Stack of calls.</p></div></details>
</section></main></body></html>
`

// qaSite is the good fixture plus a second ready topic in another part.
func qaSite(t *testing.T) string {
	t.Helper()
	root := site(t)
	edit(t, root, "assets/js/nav-data.js",
		`{ n: 2, slug: "02-later", title: "Later", ready: false }`,
		`{ n: 2, slug: "02-later", title: "Later", ready: false }
  ] },
  { part: "Part 1 — Basics", phase: 1, topics: [
    { n: 3, slug: "02-second", title: "Second", ready: true }`)
	if err := os.WriteFile(filepath.Join(root, "topics", "02-second.html"), []byte(qaPage2), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestBuildQA(t *testing.T) {
	qas, err := BuildQA(qaSite(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(qas) != 12 { // 10 in 01-demo + 2 in 02-second
		t.Fatalf("got %d entries, want 12", len(qas))
	}
	first, last := qas[0], qas[11]
	if first.Slug != "01-demo" || first.Title != "Demo" || first.Part != "Part 0" || first.Level != "fresher" {
		t.Errorf("first = %+v", first)
	}
	got := qas[10]
	if got.Slug != "02-second" || got.Part != "Part 1 — Basics" || got.Level != "mid" || got.Question != "Why defer?" {
		t.Errorf("qas[10] = %+v", got)
	}
	wantHTML := "\n    <p>Cleanup.</p><pre><code>defer f.Close()</code></pre><ul><li>runs last</li></ul>\n  "
	if got.AnswerHTML != wantHTML {
		t.Errorf("AnswerHTML = %q, want %q", got.AnswerHTML, wantHTML)
	}
	if last.Level != "experienced" || last.AnswerHTML != "<p>Stack of calls.</p>" {
		t.Errorf("last = %+v", last)
	}
	seen := map[string]bool{}
	for _, q := range qas {
		if seen[q.ID] {
			t.Fatalf("duplicate id %q", q.ID)
		}
		seen[q.ID] = true
	}
}

func TestQAIDStableAcrossInsertions(t *testing.T) {
	root := qaSite(t)
	before, _ := BuildQA(root)
	edit(t, root, "topics/02-second.html", `<section id="interview">`,
		`<section id="interview">
<details class="qa" data-level="fresher"><summary>A brand new question?</summary><div class="answer">Yes.</div></details>`)
	after, _ := BuildQA(root)
	if before[10].ID != after[11].ID || before[11].ID != after[12].ID {
		t.Fatalf("ids moved: %s,%s → %s,%s", before[10].ID, before[11].ID, after[11].ID, after[12].ID)
	}
	if !strings.HasPrefix(after[10].ID, "02-second:") || len(after[10].ID) != len("02-second:")+8 {
		t.Fatalf("id format: %q", after[10].ID)
	}
}

func TestCheckInterviewDataInSync(t *testing.T) {
	root := qaSite(t)
	if _, err := WriteQA(root); err != nil {
		t.Fatal(err)
	}
	for _, p := range Check(root, CheckOptions{}) {
		if strings.Contains(p.Msg, "interview-data") {
			t.Fatalf("fresh data reported stale: %v", p)
		}
	}
	edit(t, root, "topics/02-second.html", `<section id="interview">`,
		`<section id="interview">
<details class="qa" data-level="fresher"><summary>Added later?</summary><div class="answer">Yes.</div></details>`)
	probs := Check(root, CheckOptions{})
	found := false
	for _, p := range probs {
		found = found || strings.Contains(p.Msg, "interview-data.js is out of date")
	}
	if !found {
		t.Fatalf("stale data not reported; problems: %v", probs)
	}
}

func TestInterviewDataMayQuoteGoImports(t *testing.T) {
	root := qaSite(t)
	edit(t, root, "topics/02-second.html", `<p>Stack of calls.</p>`, `<p>Stack of calls. Group them with import ( "fmt" ) blocks.</p>`)
	if _, err := WriteQA(root); err != nil {
		t.Fatal(err)
	}
	for _, p := range Check(root, CheckOptions{}) {
		if strings.Contains(p.File, "interview-data.js") {
			t.Fatalf("generated data flagged as code: %v", p)
		}
	}
}
