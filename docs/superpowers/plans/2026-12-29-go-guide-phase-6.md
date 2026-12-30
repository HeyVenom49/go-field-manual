# Go Learning Guide — Phase 6 Implementation Plan (fill the basic gaps)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the basics the audit found missing:
- five new topics (56–60) in a new "Part 1B — Everyday Basics";
- two new sections in existing topics;
- a practice page with 40 exercises the learner solves with `go test`.

**Architecture:**
- **Topics:** the Phase 1–5 pattern: examples under `code/`, an animation under `assets/js/anim/`, a page under `topics/`, and a `ready` flip in `nav-data.js`.
- **Part 1B placement:** it goes in the `GUIDE_NAV` array right after Part 1. Prev/Next already follow array order (`GuideNav.neighbors`), so Topic 12 → 56 … 60 → 13. The only code that orders by slug is the interview page, and it changes to nav order.
- **Exercises:** starters in a nested module, `code/practice`. Solutions and identical tests in `code/exercises`. Two guards in check.sh keep them honest.

**Tech Stack:** as before: static HTML/CSS/vanilla JS over `file://`, Go 1.27 standard library only, Bun for JS tests, `tools/sitekit` (Go) for checks and generation.

**Spec:** `docs/superpowers/specs/2026-12-29-go-guide-phase-6-design.md`

## Global Constraints
- **No renumbering:** existing slugs, IDs and "Topic N" references stay unchanged.
- **Dependencies:** standard library only. No downloads, no Docker, no Kubernetes.
- **Page contract:** every topic page follows the existing contract:
  - section ids, in order: concept, animation, use-case, code, gotchas, interview, recap;
  - `details.qa[data-level]` items, and at least one `aside.js-note`;
  - title "X · Go Field Manual", with the h1 equal to the nav title;
  - kicker "Part 1B, topic NN".
- **Real outputs:** every `data-run` output is real and deterministic (run5 identical). Static figures are labeled as real captured output.
- **Version claims:** every "since Go 1.x" claim is verified in `$GOROOT/api/go1.*.txt`, the spec appendix, or by compiling.
- **Site rules:** no `fetch(`, no `type="module"`, no `/Volumes/` or `/Users/` in site output.
- **Repo and process:** the folder is not a git repo, so there are no commit steps. Progress is recorded in the ledger, `.superpowers/sdd/2026-12-29-go-guide-phase-6/progress.md`.
- **Nav titles (exact):**
  - Part: "Part 1B — Everyday Basics", phase 6.
  - Topics:
    - 56 `56-input-formatting` "Printing, Formatting & Reading Input"
    - 57 `57-time` "Dates, Times & Durations"
    - 58 `58-recursion` "Recursion"
    - 59 `59-text-processing` "Text Processing: strconv, regexp & unicode"
    - 60 `60-sort-math-rand` "Sorting, Math & Random Numbers"

## Review Focus
1. **Reading order:** a learner pressing Next from Topic 12 should land on 56, and Next from 60 should land on 13. A sorted-by-number assumption anywhere would break this. → Task 1 adds a JS test that `GuideNav.neighbors` follows array order with out-of-order numbers, and Task 9's browser flow checks the pager on 12, 56, 60 and 13.
2. **Starter tests passing untouched:** the exercise would teach nothing. → Task 1's `practice` check runs the starters' tests and requires every package to FAIL (40/40).
3. **Solutions drifting from tests:** a test is fixed in one copy but not the other. → Task 1's sitekit check fails unless each `code/practice/<ex>/*_test.go` is byte-identical to `code/exercises/<ex>/*_test.go`.
4. **Time examples that depend on the machine's clock or zone:** the outputs would differ between runs and machines. → Topic 57's examples use fixed instants and explicit `time.LoadLocation` or `time.FixedZone`, with no `time.Now()` in printed output. run5 must be identical, and the Task 3 step also runs the examples with `TZ=America/New_York` and `TZ=Asia/Kolkata` and diffs the output.
5. **Random examples changing between runs:** Topic 60 and exercise ex24 use `rand.New(rand.NewPCG(seed1, seed2))` for printed output, and the page explains why. run5 is identical; the ex24 tests assert determinism for a fixed seed.

---

### Task 1: Infrastructure: Part 1B, practice plumbing, guards

**Files:**
- Modify: `assets/js/nav-data.js`:
  - add the Part 1B object after Part 1, with topics 56–60 `ready: false`;
  - add `practice: false` to `GUIDE_PAGES`.
- Modify: `assets/js/core.js`:
  - `extraLinks` gets `["practice", "Practice"]` after "Interview prep";
  - the home init must not run on `data-page` pages (already true).
- Modify: `assets/js/interview-page.js`: order topics and parts by `GUIDE_NAV` when it's present; fall back to number order.
- Modify: `index.html` copy ("60 topics in twelve parts…") and the `interview.html` lede fallback numbers.
- Create: `code/practice/go.mod` (`module goguide/practice`, same `go` line as `code/go.mod`) and `code/practice/README.md` (how to run).
- Create: `code/exercises/doc.go` (`package exercises`, a doc comment only).
- Modify: `tools/sitekit/check.go`: new check `practice()`.
- Modify: `check.sh`: new stage `== practice` (after "Go tests").
- Test: `tests/js/nav.test.js` (or the existing nav test file), `tools/sitekit/check_test.go`.

**Interfaces:**
- **Produces:**
  - `GUIDE_PAGES.practice` (boolean).
  - Exercise directory name `exNN-kebab` (e.g. `ex01-fizzbuzz`), the same in both trees.
  - Package name = the kebab part with no dashes (e.g. `fizzbuzz`).
  - Files: `<pkg>.go` and `<pkg>_test.go`. Tests are internal (same package), so the test file is identical in both trees.

- [ ] **Step 1: JS test (RED).** `neighbors` follows array order:
  ```js
  const nav = [{ part: "P1", topics: [{ n: 12, slug: "12-a", ready: true }] },
               { part: "P1B", topics: [{ n: 56, slug: "56-b", ready: true }, { n: 60, slug: "60-c", ready: true }] },
               { part: "P2", topics: [{ n: 13, slug: "13-d", ready: true }] }];
  expect(GuideNav.neighbors(nav, "12-a").next.slug).toBe("56-b");
  expect(GuideNav.neighbors(nav, "60-c").next.slug).toBe("13-d");
  expect(GuideNav.neighbors(nav, "13-d").prev.slug).toBe("60-c");
  ```
  This may pass on first run, since `neighbors` already uses array order. If it does, record that in the ledger as a finding (it pins existing behavior) rather than forcing a failure.
- [ ] **Step 2: sitekit tests (RED)** in `check_test.go`, on fixture trees under `tools/sitekit/testdata/practice-*`:
  - `TestPracticeTestsIdentical`: a fixture whose practice test differs by one byte → a problem mentioning both paths.
  - `TestPracticeMissingStarter`: an exercise in `code/exercises` with no `code/practice` twin → a problem.
  - `TestPracticeOK`: identical pair → no problems.

  Run `cd tools && go test ./sitekit -run Practice`. Expected: FAIL (`practice` not defined).
- [ ] **Step 3:** Implement `func (c *checker) practice()`:
  - walk `code/exercises/ex*/`;
  - for each `*_test.go`, compare bytes with `code/practice/<same path>`;
  - report missing or different files;
  - call it from `Check`.

  Run the tests. Expected: PASS.
- [ ] **Step 4:** Add the `check.sh` stage:
  ```sh
  echo "== practice";  (cd code/practice && test -z "$(gofmt -l .)" && go vet ./... && n=$(go test -count=1 ./... 2>&1 | grep -c '^FAIL	') && want=$(ls -d ex*/ 2>/dev/null | wc -l | tr -d ' ') && [ "$n" = "$want" ] && echo "starters: $n/$want fail their tests, as they should")
  ```
  With zero exercises, n=0 and want=0, so the stage passes.
- [ ] **Step 5:** Nav, links and interview ordering.
  - Run `./check.sh`. Expected: exit 0, `site OK`, the practice stage prints `0/0`.
  - Run `bun tools/browser/check.js index.html interview.html`. Expected: OK, and Part 1B shows on the roadmap as "coming in phase 6".

### Task 2: Topic 56 — Printing, Formatting & Reading Input

**Files:**
- Create: `code/56-input-formatting/{verbs,width,scan,lines,args}/main.go`.
  - `scan` and `lines` read from a `strings.Reader` that stands in for stdin, so the output is deterministic. The page shows how to swap in `os.Stdin`.
- Create: `assets/js/anim/fmt-verbs.js`; `topics/56-input-formatting.html`.

**Content that must be there:**
- **Verbs:** `%v %+v %#v %T %d %b %o %x %X %c %q %U %e %f %g %s %p %t %%`, as a table with real output.
- **Width, precision and flags:** `%8.2f`, `%-10s`, `%05d`, `%+d`, `%*d`.
- **Print families:** Print/Println/Printf vs Sprint* vs Fprint*. Errorf with `%w` is a forward reference to Topic 19.
- **Stringer and errors:** the `String()` method, and its infinite-recursion gotcha (`Sprintf("%v", s)` inside `String`). Also `%v` on errors.
- **Reading input:** `fmt.Scan`/`Scanln`/`Sscanf` and their pitfalls; `bufio.Scanner` lines and words; `bufio.Reader.ReadString('\n')`. Cover the trailing newline and `\r\n` on Windows.
- **Command-line arguments:** `os.Args` basics. `flag` is a forward reference to Topic 50.
- **Q&As:** 10–12, at all three levels. Examples: "%v vs %+v vs %#v", "why does fmt.Scan skip newlines", "how do you read a large file line by line", "Println vs Printf performance in hot paths".

- [ ] **Step 1:** Write the examples. `$SP/run5.sh 56-input-formatting verbs width scan lines args` → no NONDETERMINISTIC, no EXIT.
- [ ] **Step 2:** Write the animation. Smoke-test it with the `bun -e` stub (every step renders).
- [ ] **Step 3:** Write the page and mark it ready.
  - Run `./check.sh`. Expected: exit 0 and site OK.
  - Take a screenshot at step 1 and the final step (with the perl alarm wrapper) and review it.

### Task 3: Topic 57 — Dates, Times & Durations

**Files:**
- Create: `code/57-time/{layout,durations,zones,monotonic}/main.go` and `code/57-time/billing/{billing.go,billing_test.go}`.
- Create: `assets/js/anim/time-layout.js`; `topics/57-time.html`.

**Interfaces:**
- **Produces** `billing.NextBillingDate(start time.Time, months int) time.Time`. It clamps to the last day of the month (Jan 31 + 1 month = Feb 28/29), whereas `AddDate` normalizes (Jan 31 + 1 month = Mar 3 in 2025).

**Content that must be there:**
- **The reference layout:** `Mon Jan 2 15:04:05 MST 2006` (01/02 03:04:05PM '06 -0700), with an animation that maps each field.
- **Layout constants:** `time.RFC3339`, `time.DateOnly`, `time.DateTime` (DateOnly and DateTime are Go 1.20; verified in api/go1.20.txt).
- **Parsing:** `Parse` vs `ParseInLocation`.
- **Durations:** `time.Duration` arithmetic, `Since`/`Until`, `Truncate`/`Round`, and the `time.Duration(n) * time.Second` conversion gotcha.
- **Time zones:** `LoadLocation`, `In`, and storing UTC.
- **Monotonic clock:** comparing with `Equal`, not `==`.
- **Timers:** a pointer to Topic 23.
- **Month arithmetic:** the AddDate surprise, solved by `billing`.
- **JSON:** `time.Time` marshals to RFC 3339.
- **Q&As:** 10–12.

- [ ] **Step 1: Billing tests (RED)** in `billing_test.go`:
  ```go
  d := func(y int, m time.Month, day int) time.Time { return time.Date(y, m, day, 9, 0, 0, 0, time.UTC) }
  cases := []struct{ start time.Time; months int; want time.Time }{
    {d(2025, 1, 31), 1, d(2025, 2, 28)},
    {d(2024, 1, 31), 1, d(2024, 2, 29)},
    {d(2025, 1, 15), 1, d(2025, 2, 15)},
    {d(2025, 3, 31), 1, d(2025, 4, 30)},
    {d(2025, 12, 31), 2, d(2026, 2, 28)},
    {d(2025, 1, 31), 12, d(2026, 1, 31)},
  }
  ```
  Also: keeps the start's location and time of day (an `Asia/Kolkata` case). Run them and watch them FAIL.
- [ ] **Step 2:** Implement `NextBillingDate`. The tests PASS.
- [ ] **Step 3:** Write the examples.
  - All printed instants are fixed; no `time.Now()` in printed output.
  - `$SP/run5.sh 57-time layout durations zones monotonic` is clean.
  - `TZ=America/New_York` and `TZ=Asia/Kolkata` runs give byte-identical output (Review Focus 4).
- [ ] **Step 4:** Write the animation and page, mark the topic ready, run `./check.sh`, and take screenshots, as in Task 2.

### Task 4: Topic 58 — Recursion

**Files:**
- Create: `code/58-recursion/{factorial,stack,memo,tree,overflow}/main.go` and `code/58-recursion/walk/{walk.go,walk_test.go}`.
- Create: `assets/js/anim/call-stack.js` (frames pushed and popped for `fact(4)`); `topics/58-recursion.html`.

**Interfaces:**
- **Produces:**
  - `walk.Node{Name string; Size int; Children []*Node}`;
  - `walk.TotalSize(n *Node) int`;
  - `walk.Paths(n *Node) []string`: depth-first, "/"-joined, in child order;
  - `walk.TotalSizeIter(n *Node) int`: an explicit-stack version that must agree with `TotalSize`.

**Content that must be there:**
- base case and recursive case;
- the call stack (animated);
- Go has no tail-call optimization;
- goroutine stacks grow (Topic 28), up to a maximum (1 GB on 64-bit), and then a fatal "goroutine stack exceeds" error.
  - The `overflow` example shows a captured, real, trimmed message as a static figure. Do not data-run it.
- memoized Fibonacci (map) vs naive, with call counts;
- trees and nested JSON or directories;
- converting to iteration with an explicit stack;
- when to prefer a loop;
- links to Topic 54 (backtracking, BFS).

Q&As: 10–12.

- [ ] **Step 1: walk tests (RED):**
  - `TotalSize` of a 3-level fixture = 1234;
  - `Paths` = `["root", "root/a", "root/a/x", "root/b"]`;
  - `TotalSizeIter == TotalSize` on the fixture and on a 10 000-deep chain;
  - `TotalSize(nil) == 0`.

  Watch them FAIL.
- [ ] **Step 2:** Implement. The tests PASS. Mutation check: drop the base case in `TotalSizeIter`, the tests fail, then restore it.
- [ ] **Step 3:** Examples (run5), animation, page, ready flag, `./check.sh`, screenshots.

### Task 5: Topic 59 — Text Processing: strconv, regexp & unicode

**Files:**
- Create: `code/59-text-processing/{strconv,regexp,unicode,fields}/main.go` and `code/59-text-processing/logparse/{logparse.go,logparse_test.go}`.
- Create: `assets/js/anim/regexp-match.js`; `topics/59-text-processing.html`.

**Interfaces:**
- **Produces:**
  - `logparse.Entry{Time string; Level string; Msg string; Fields map[string]string}`;
  - `logparse.Parse(line string) (Entry, error)` for lines like `2026-12-29T10:00:00Z level=warn msg="disk 91% full" host=db1`;
  - `logparse.ErrMalformed`, wrapped with the offending line.

**Content that must be there:**
- **strconv:** `Atoi`, `ParseInt(s, base, bits)`, `ParseFloat`, `ParseBool`, `FormatInt`, `Quote`/`Unquote`, `AppendInt`; `*NumError` with `errors.As`; range errors.
- **regexp:**
  - `MustCompile` at package level;
  - `FindAllString`, `FindStringSubmatch`, named groups `(?P<name>)`, `ReplaceAllString` with `$1`;
  - RE2 has no backreferences or lookaround, and guarantees linear time (why that matters for user input);
  - when `strings` is enough (it's faster).
- **unicode:** `unicode.IsLetter`/`IsDigit`/`IsSpace`, `strings.FieldsFunc`, `utf8.ValidString`. Topic 11 is a cross-reference.

Q&As: 10–12.

- [ ] **Step 1: logparse tests (RED):**
  - the example line parses to Level "warn", Msg "disk 91% full", Fields `{"host": "db1"}`;
  - a quoted value with `=` inside is kept whole;
  - a missing `level=` → `errors.Is(err, ErrMalformed)`;
  - an unterminated quote → ErrMalformed;
  - an empty line → ErrMalformed.

  Watch them FAIL.
- [ ] **Step 2:** Implement (regexp for the key/value pairs, strconv.Unquote for quoted values). The tests PASS.
- [ ] **Step 3:** Examples (run5), animation, page, ready flag, `./check.sh`, screenshots.

### Task 6: Topic 60 — Sorting, Math & Random Numbers

**Files:**
- Create: `code/60-sort-math-rand/{sorting,stable,math,floats,random}/main.go` and `code/60-sort-math-rand/leaderboard/{leaderboard.go,leaderboard_test.go}`.
- Create: `assets/js/anim/sort-compare.js`; `topics/60-sort-math-rand.html`.

**Interfaces:**
- **Produces:**
  - `leaderboard.Player{Name string; Score int; JoinedAt int}`;
  - `leaderboard.Rank(ps []Player) []Player`: score descending, then JoinedAt ascending, then Name ascending. It must not modify its input.

**Content that must be there:**
- **Sorting:**
  - `slices.Sort`, `slices.SortFunc` with `cmp.Compare` and `cmp.Or` for multi-key sorts (cmp.Or is Go 1.22; verified);
  - `slices.SortStableFunc`;
  - legacy `sort.Slice`/`sort.Sort` (you'll see them in old code);
  - `slices.BinarySearch`.
- **math:**
  - `math.MaxInt64`, `Inf`, `NaN`;
  - `NaN != NaN` and sorting NaNs;
  - float rounding (`0.1+0.2`) and `math.Round`;
  - integer overflow wraps silently (Topic 5 is a cross-reference);
  - `math/big` briefly.
- **Random numbers:**
  - `math/rand/v2` (Go 1.22; verified): `rand.IntN`, `rand.N`, seeded `rand.New(rand.NewPCG(a, b))` for reproducible output;
  - `crypto/rand` for tokens (`rand.Text`, Go 1.24; verified; Topic 44 is a cross-reference).

Q&As: 10–12.

- [ ] **Step 1: leaderboard tests (RED):**
  - the ranking for a 6-player fixture with score ties and JoinedAt ties;
  - the input slice is unchanged (compare it with a `slices.Clone` taken before);
  - an empty input gives an empty, non-nil result.

  Watch them FAIL.
- [ ] **Step 2:** Implement. The tests PASS. Mutation check: drop the JoinedAt tie-break → FAIL → restore.
- [ ] **Step 3:** Examples (run5; random uses fixed PCG seeds), animation, page, ready flag, `./check.sh`, screenshots.

### Task 7: New sections in Topics 04 and 13

**Files:**
- Create: `code/04-types/definedtypes/main.go` and `code/13-structs-methods/anonstruct/main.go`.
- Modify: `topics/04-types.html` and `topics/13-structs-methods.html`.

**Content that must be there:**
- **Topic 04, h3 "Defined types and aliases":**
  - `type Celsius float64` vs `type Temp = float64`;
  - why `Celsius(f)` needs a conversion;
  - a method on a defined type;
  - aliases share methods and identity;
  - when each is used (domain types vs gradual refactors);
  - one gotcha;
  - 1 new Q&A (mid).
- **Topic 13, h3 "Anonymous structs":**
  - table-driven test cases;
  - one-off JSON shapes;
  - comparison and assignability rules between identical anonymous struct types;
  - 1 new Q&A (fresher).

- [ ] **Step 1:** Examples (run5) and sections. `./check.sh` → exit 0. The interview data count rises by exactly 2 plus the Task 2–6 additions.

### Task 8: `practice.html` and 40 exercises

**Files:**
- Create: `code/exercises/exNN-*/{pkg.go, pkg_test.go}` (solutions) and `code/practice/exNN-*/{pkg.go, pkg_test.go}` (starters; bodies are `panic("TODO: …")` or a zero return).
- Create: `practice.html` and `assets/js/practice.js` (Solved checkboxes, localStorage key `goguide:solved`, a "N of 40 solved" count, a filter by Part, and a "show unsolved only" toggle).
- Modify:
  - `assets/css/guide.css`;
  - `nav-data.js` (`GUIDE_PAGES.practice = true`);
  - each listed topic page's recap: add `<p class="practice-link">Practise: <a href="../practice.html#exNN">Title</a>…</p>`;
  - `index.html` (a third "When you're revising" card).

**Each exercise on the page:**
- `<article class="ex" id="exNN" data-topic="<slug>" data-part="<part>">`;
- title, level (warm-up / core / stretch), topic link, statement, example;
- a starter figure `data-src="practice/exNN-…/pkg.go"`;
- a `<details>` with the tests (`data-src` of the test file);
- a `<details>` "Hint";
- a `<details>` "Solution" (`data-src="exercises/exNN-…/pkg.go"`);
- the run line: `cd code/practice && go test ./exNN-…/`.

**The 40 exercises** (directory, topic, signature; L = level: W warm-up, C core, S stretch):

| # | dir | topic | signature | L |
|---|---|---|---|---|
| 01 | ex01-fizzbuzz | 06 | `func FizzBuzz(n int) []string` | W |
| 02 | ex02-poweroftwo | 05 | `func IsPowerOfTwo(n int) bool` (bit trick; 0 and negatives false) | W |
| 03 | ex03-average | 04 | `func Average(nums []int) float64` (empty → 0) | W |
| 04 | ex04-grade | 06 | `func Grade(score int) (string, bool)` (A ≥90 … F <60; ok false outside 0–100) | W |
| 05 | ex05-minmax | 07 | `func MinMax(nums ...int) (min, max int, ok bool)` | W |
| 06 | ex06-counter | 07 | `func NewCounter() (inc func() int, get func() int)` | C |
| 07 | ex07-trace | 08 | `func Trace(log *[]string, name string) func()` (appends "enter name", returned func appends "exit name"; used as `defer Trace(&log, "f")()`) | C |
| 08 | ex08-reverse | 09 | `func Reverse(s []int)` (in place) | W |
| 09 | ex09-chunk | 09 | `func Chunk(s []int, size int) [][]int` (chunks must not alias each other's capacity; size ≤ 0 → nil) | C |
| 10 | ex10-wordcount | 10 | `func WordCount(text string) map[string]int` (lower-case, split on non-letters) | W |
| 11 | ex11-anagrams | 10 | `func GroupAnagrams(words []string) [][]string` (groups sorted internally, then by first word) | S |
| 12 | ex12-reversestring | 11 | `func ReverseString(s string) string` (rune-safe) | W |
| 13 | ex13-palindrome | 11 | `func IsPalindrome(s string) bool` (letters and digits only, case-insensitive, Unicode) | C |
| 14 | ex14-swap | 12 | `func Swap(a, b *int)` | W |
| 15 | ex15-receipt | 56 | `type Item struct{Name string; Price float64; Qty int}`; `func Receipt(items []Item) string` (fixed columns `%-12s%4d%9.2f`, plus a total line) | C |
| 16 | ex16-readnumbers | 56 | `func ReadNumbers(r io.Reader) ([]int, error)` (whitespace-separated; error names the bad token) | C |
| 17 | ex17-daysuntil | 57 | `func DaysUntil(from, to time.Time) int` (calendar days in from's location; negative if past) | C |
| 18 | ex18-ago | 57 | `func Ago(d time.Duration) string` ("just now" <1m, "1 minute ago", "5 minutes ago", hours, days) | C |
| 19 | ex19-power | 58 | `func Power(base, exp int) int` (recursive fast exponentiation, exp ≥ 0) | W |
| 20 | ex20-treedepth | 58 | `type Node struct{Val int; Children []*Node}`; `func Depth(n *Node) int` (nil → 0) | C |
| 21 | ex21-parsekv | 59 | `func ParseKV(s string) (map[string]int, error)` ("a=1, b=22"; wraps the strconv error) | C |
| 22 | ex22-emails | 59 | `func ExtractEmails(text string) []string` (regexp; deduplicated, first-seen order) | C |
| 23 | ex23-topn | 60 | `func TopN(scores map[string]int, n int) []string` (score desc, name asc) | C |
| 24 | ex24-sample | 60 | `func Sample(r *rand.Rand, s []string, k int) []string` (no repeats; same seed → same result; k > len → all, shuffled) | S |
| 25 | ex25-rect | 13 | `type Rect struct{W, H float64}`; `Area()`, `Perimeter()`, `(*Rect) Scale(f float64)` | W |
| 26 | ex26-account | 13 | `type Account struct{…}`; `Deposit(int)`, `Withdraw(int) bool`, `Balance() int` | C |
| 27 | ex27-shapes | 14 | `type Shape interface{Area() float64}`; `Circle`, `Square`; `func TotalArea(shapes []Shape) float64` | C |
| 28 | ex28-stringer | 14 | `type Stack []int`; `func (s Stack) String() string` → "[1 2 3]" (top last) | W |
| 29 | ex29-embedding | 15 | `type Animal struct{Name string}`, `Describe() string`; `type Dog struct{Animal; Breed string}` with its own `Describe` | C |
| 30 | ex30-filter | 16 | `func Filter[T any](s []T, keep func(T) bool) []T` | W |
| 31 | ex31-set | 16 | `type Set[T cmp.Ordered] struct{…}`; `NewSet`, `Add`, `Has`, `Len`, `Items() []T` (sorted) | C |
| 32 | ex32-evens | 18 | `func Evens(limit int) iter.Seq[int]` (must stop when the caller breaks) | C |
| 33 | ex33-parseage | 19 | `var ErrNegative`; `func ParseAge(s string) (int, error)` (wraps the strconv error; `errors.Is` works) | C |
| 34 | ex34-validation | 19 | `type ValidationError struct{Field, Msg string}`; `func ValidateUser(name string, age int) error` | C |
| 35 | ex35-safedivide | 20 | `func SafeDivide(a, b int) (q int, err error)` (recover the panic into an error) | C |
| 36 | ex36-parallelsum | 21 | `func ParallelSum(nums []int, parts int) int` | C |
| 37 | ex37-pipeline | 22 | `func Squares(nums []int) <-chan int` (in order, closed at the end) | C |
| 38 | ex38-timeout | 23 | `func WithTimeout(f func() int, d time.Duration) (int, bool)` | C |
| 39 | ex39-safecounter | 24 | `type SafeCounter struct{…}`; `Inc(key string)`, `Value(key string) int` (concurrency-safe) | C |
| 40 | ex40-workerpool | 26 | `func WorkerPool(jobs []int, workers int, f func(int) int) []int` (results in input order) | S |

- [ ] **Step 1:** For each exercise, write the test file first and copy it byte-for-byte to both trees. Then write the starter. The practice stage must report `k/k fail` as exercises are added (RED for every starter).
  - Tests must cover the edge cases named in the table.
  - Concurrency exercises (36–40) must pass `go test -race`, and their tests must use at least 100 goroutines or 4 workers.
  - ex38 must not take longer than 200 ms per test.
- [ ] **Step 2:** Write each solution in `code/exercises`. Run `cd code && go test -race ./exercises/...`. Expected: PASS. Mutation check on 3 exercises (09 aliasing, 24 repeats, 40 order): break the solution, the tests fail, restore it.
- [ ] **Step 3:** Write the page and JS. Run `./check.sh`. Expected:
  - the practice stage prints `starters: 40/40 fail their tests, as they should`;
  - the sitekit identical-tests check passes;
  - site OK.
- [ ] **Step 4:** Browser flow on `practice.html`:
  - tick ex01 Solved, reload (same profile), and see "1 of 40 solved";
  - the "unsolved only" toggle hides ex01;
  - the Part filter "Part 1B" shows exactly ex15–ex24;
  - the `#ex21` anchor scrolls to it.

  Take screenshots in light, dark and at 390 px.

### Task 9: Cheatsheet, interview page, home, verification

**Files:**
- Modify:
  - `cheatsheet.html`: a Part 1B section with fmt verbs, a time layout, recursion, strconv/regexp and sorting snippets, each also in `code/cheatsheet` (guard test). Version table rows: `time.DateOnly` (1.20), `math/rand/v2` and `cmp.Or` (1.22).
  - `index.html`: a "practice" link in "Coming back after months?", and the route copy.
- Update memory (`go-guide-status.md`) at the end.

- [ ] **Step 1:** Cheatsheet additions. Run `cd code && go test ./cheatsheet`. Expected: PASS with more snippets.
- [ ] **Step 2:** Run `./check.sh --browser`. Expected:
  - exit 0;
  - all 64 pages OK (index, 60 topics, cheatsheet, interview, practice);
  - interview data N = the `details.qa` total;
  - starters 40/40 fail.

  Then a second plain run.
- [ ] **Step 3: Browser flows:**
  - Next from 12 → 56, from 60 → 13, Prev from 13 → 60;
  - the home roadmap shows Part 1B after Part 1, and the progress line reads "of the 60 topics";
  - the interview page's topic picker lists Part 1B after Part 1;
  - searching "reference time" finds 57, "recursion" finds 58, "regexp" finds 59;
  - the sidebar "Practice" link works from a topic page and from home.
- [ ] **Step 4: Greps:**
  - no `time.Now()` in data-run output paths for Topic 57;
  - no `/Volumes/` or `/Users/` in site output;
  - every topic 56–60 page has 10–12 Q&As at all three levels.
- [ ] **Step 5:** Self-review against Review Focus, the ledger "Final review" line, the memory update, and a report to the user (rulings with costs, deferred minors).
