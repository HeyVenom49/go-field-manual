# Go Learning Guide — Phase 5 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Finish the guide. Add topics 46–55 (Part 8 Production, Part 9 Tools & DevOps, Part 10 Interview Prep), `cheatsheet.html`, and `interview.html` (every Q&A in one place, filterable, with a quiz mode), all at the Phase 1–4 quality bar.

**Architecture:** Topic tasks follow the established pattern: examples under `code/`, one animation under `assets/js/anim/`, one page under `topics/`, and a `ready: true` flip in `assets/js/nav-data.js`. Two new site-level pieces need infrastructure:

- A `sitekit qa` command that extracts every `details.qa` from the topic pages into a generated `assets/js/interview-data.js`.
- A tested `assets/js/interview.js` holding the filter, quiz and "know it / review again" logic.

Task 1 builds both. The two pages come last because they read everything the topic tasks produce.

**Tech Stack:** HTML/CSS/vanilla JS over `file://`, SVG animations, Go 1.27 (go1.27.5), Bun 1.4, the existing sitekit tool. Docker is available, but the only images on the machine are `postgres:17-alpine` and `redis:7-alpine`, plus the user's own images, which this plan never touches. `kubectl` is installed, but this plan never contacts a cluster.

**Spec:** `docs/superpowers/specs/2026-12-28-go-learning-guide-design.md`:
- §7 site structure, including `cheatsheet.html` and `interview.html`.
- "Shared site features": interview page filters by level and topic, a "random question" quiz mode, and "know it / review again" marks; print-friendly cheatsheet.
- §9 Parts 8–10, topics 46–55.
- §10 Phase 5.
- §11 quality checks.

The markup contract and per-topic steps come from the Phase 1 plan ("Tasks 7–18"). All Phase 2–4 rules still apply.

## Global Constraints

- Everything works over `file://`: no literal `fetch(`, no `type="module"`, scripts load with `defer`.
- Topic page contract:
  - `body[data-slug]`; sections `concept`, `animation`, `use-case`, `code`, `gotchas`, `interview`, `recap`;
  - Q&As are `details.qa[data-level=fresher|mid|experienced]`, with all three levels present;
  - at least one `aside.js-note`;
  - the kicker reads "Part N, topic NN";
  - `<title>` and h1 match the nav-data title.
- Q&A minimum per topic:
  - ≥12 for 47, 49, 53, 54, 55;
  - ≥10 for 46, 48, 50, 51, 52.
- Printed output on a page comes from real runs: `data-run` and `data-test` where possible. Static output is labeled with where it came from.
- **Offline only.** The `code/` module stays stdlib-only. `code/ext` builds with `GOPROXY=off`.
  - Probed today: Prometheus `client_golang`, `k8s.io/client-go` and its dependencies, and NATS are not in the module cache.
  - OpenTelemetry v1.44.0 and Cobra v1.10.2 are cached, but neither builds offline: each is missing a dependency (`go-logr/logr` v1.2.2 `.mod`; `cpuguy83/go-md2man/v2`).
  - Without the download approval in Open question 2, these appear only as snippets labeled "not compiled by the guide". The runnable teaching uses the standard library.
- **Version claims** are checked against `$GOROOT/api/go1.*.txt` or `internal/godebugs/table.go` before writing "since Go 1.x". Verified so far:
  - container-aware GOMAXPROCS (`containermaxprocs`, `updatemaxprocs`): Go 1.25;
  - `runtime.SetDefaultGOMAXPROCS`: Go 1.25;
  - `os.CopyFS`: Go 1.23.
- Deliberately non-compiling code goes under `testdata/` with a static figure. Vulnerable snippets carry `// VULNERABLE:`. Output never prints ports, timestamps, durations or local paths.
- Docker use is limited to what Open question 1 approves. Every container or image this plan creates is named `guide-*` and removed at the end of its task.
- No local paths (`/Volumes/`, `/Users/`) and no personal details in site output.

## Review Focus

1. **Interview data drifting from the pages.** A Q&A is edited but `interview-data.js` isn't regenerated. → `check.sh` regenerates it every run, and `sitekit check` fails if the number of entries in `interview-data.js` differs from the number of `details.qa` across the topic pages (Task 1 test `TestCheckInterviewDataInSync`).
2. **Quiz marks lost or misattributed when Q&As change.** Marks keyed by position would jump to the wrong question when a Q&A is inserted. → Question IDs are `slug + ":" + FNV-1a-32 hex of the question text` (Task 1 test `TestQAIDStableAcrossInsertions`). Marks for IDs that no longer exist are ignored, never shown.
3. **Answer HTML breaking the interview page.** Answers contain code, lists and `<pre>` blocks. → They're copied verbatim as HTML, the page is the same origin as our own content, and a JS test renders an answer containing `<pre><code>` and a list (Task 1 `interview.test.js`, "renders answer HTML").
4. **Non-deterministic output in the new examples.** Timing (performance, rate limiters), map order (gotchas, consistent hashing) and goroutine order (fan-out) break the "page matches the real run" rule. → Fake clocks and seeded RNGs, sorted output, and `run5` (5 identical runs) for every `data-run`. Real benchmark timings are static figures, as in topic 32.
5. **The cheatsheet failing on paper.** → The cheatsheet task screenshots print emulation (`--print` added to `tools/browser/check.js`). Code blocks must not be cut across pages (`break-inside: avoid`) and the sidebar must be hidden.

---

### Task 1: Infrastructure — interview data, interview logic, page chrome links

**Files:**
- Create:
  - `tools/sitekit/qa.go`
  - `tools/sitekit/qa_test.go`
  - `assets/js/interview.js`
  - `tests/js/interview.test.js`
- Modify:
  - `tools/sitekit/main.go` (a `qa` subcommand)
  - `tools/sitekit/check.go` (the sync check, plus `cheatsheet.html` and `interview.html` as non-topic pages)
  - `check.sh` (a `== interview data` stage after `search index`; browser stage adds `cheatsheet.html interview.html` once they exist)
  - `assets/js/core.js` (sidebar footer links "Cheatsheet" and "Interview prep")
  - `tools/browser/check.js` (a `--print` flag that emulates print media for screenshots)

**Interfaces:**
- **Produces, Go:** `type QA struct { ID, Slug, Title, Part, Level, Question, AnswerHTML string }` (JSON keys `id, slug, title, part, level, q, a`).
- **Produces, Go:** `func BuildQA(root string) ([]QA, error)`, which reads `topics/*.html` in slug order and `nav-data.js` for the part names.
- **Produces, Go:** `func WriteQA(root string) (int, error)`, which writes `assets/js/interview-data.js` as `/* GENERATED … */ window.INTERVIEW_DATA = [...]`.
- **Produces, Go:** `func qaID(slug, question string) string`, which returns `slug + ":" + fmt.Sprintf("%08x", fnv32a(cleanText(question)))`.
- **Produces, JS:** `window.GuideInterview` (also `module.exports`) with:
  - `filter(data, {levels: Set, slugs: Set, status: "all"|"review"|"unmarked"}, marks)` → array;
  - `pickRandom(list, rng)` → item or `null`;
  - `loadMarks(storage)` → `{[id]: "know"|"review"}`, from key `goguide:qa`, ignoring bad JSON;
  - `setMark(storage, id, mark|null)`;
  - `render(container, item)`, which shows the question and a "Show answer" toggle revealing `AnswerHTML`.

- [ ] **Step 1: Write the failing Go tests** in `qa_test.go`. The fixture has two topic pages with three Q&As across all levels, and one answer containing `<pre><code>` and `<ul>`.
  - `TestBuildQA`: 3 entries, in page order; `Level` and `Part` are correct; `AnswerHTML` is exactly the inner HTML of `div.answer`.
  - `TestQAIDStableAcrossInsertions`: inserting a new Q&A before an existing one leaves the existing ID unchanged.
  - `TestCheckInterviewDataInSync`: a stale `interview-data.js` (2 entries, 3 on the pages) produces a problem containing `"interview-data.js is out of date"`.
- [ ] **Step 2:** `cd tools && go test ./sitekit/ -run 'QA|InterviewData'` → FAIL (undefined: `BuildQA`).
- [ ] **Step 3:** Implement `qa.go`, the `qa` subcommand and the sync check. Reuse `clean` and `text` from `index.go`.
- [ ] **Step 4:** `go test ./sitekit/` → PASS (the whole sitekit suite).
- [ ] **Step 5: Write the failing JS tests** in `tests/js/interview.test.js`:
  - `filter` with `levels={"mid"}` returns only mid questions;
  - `status:"review"` returns only IDs marked review;
  - `pickRandom([], rng)` is `null`, and with `rng=() => 0.99` it picks the last item;
  - `loadMarks` returns `{}` on corrupt JSON;
  - "renders answer HTML": after `render` the answer is hidden until the toggle is clicked, and it then contains the `<pre>` element.
- [ ] **Step 6:** `bun test tests/js/interview.test.js` → FAIL. Implement `interview.js` in the same plain-script style as `core.js`. Run `bun test tests/js` → PASS.
- [ ] **Step 7:** Add the sidebar footer links in `core.js`, relative to the page depth (`../cheatsheet.html` from topics, `cheatsheet.html` from home). They are hidden until the target pages exist, via a `GUIDE_PAGES = {cheatsheet: false, interview: false}` flag in `nav-data.js` that Tasks 12 and 13 flip. A `core.test.js` case covers both depths.
- [ ] **Step 8:** `./check.sh` → `site OK`, and `interview data: N questions` where N equals the current Q&A count (488 across topics 1–45 today).

### Tasks 2–11: Topic pages 46–55

Each task follows the per-topic steps (examples → `run5` → animation → page → nav flip → `./check.sh` with the log saved to a file → two screenshots, layout fixed → ledger line).

| Task | Topic | Slug | Animation | Use case | Must cover | Code |
|---|---|---|---|---|---|---|
| 2 | 46 | `46-docker` | `docker-layers`: build stage (Go toolchain, source) → `go build` → only the binary copied into a `scratch`/distroless stage; layer cache hit vs miss when only `main.go` changes | Shrinking the capstone's image from ~1 GB to ~10 MB and making rebuilds fast | Multi-stage builds, `CGO_ENABLED=0`, static binaries, `scratch` vs distroless vs alpine, layer ordering (`go.mod` first), `.dockerignore`, non-root user, CA certificates and tzdata, `-trimpath -ldflags "-s -w -X main.version=…"`, PID 1 and SIGTERM (Topic 39), HEALTHCHECK vs Kubernetes probes, container-aware GOMAXPROCS (Go 1.25) | `code/46-docker/buildinfo` (`debug.ReadBuildInfo`, a `-X` version variable, `runtime.GOMAXPROCS`; data-run). Static multi-stage Dockerfile and `.dockerignore`. **If Q1 is approved:** a real `FROM scratch` image of the capstone, built from a locally cross-compiled `linux/arm64` binary (no image pulls), with `docker images` size and `docker run` `/healthz` output as static figures; image `guide-shortener` removed afterwards |
| 3 | 47 | `47-observability` | `trace-spans`: one request crossing gateway → orders → inventory with a `traceparent` header; spans nest on a timeline; a slow span is found | Finding why checkout p99 jumped to 2s | Logs vs metrics vs traces, RED and USE methods, Prometheus model (counter, gauge, histogram, labels, cardinality), the `/metrics` text format, OpenTelemetry concepts (provider, tracer, span, context propagation, exporter, collector), W3C `traceparent`, correlating logs with `trace_id` (Topic 39 `slog`), SLIs, SLOs and error budgets, alerting on symptoms | `code/47-observability/{metrics (hand-written counter + histogram middleware rendering the Prometheus text format; scraped via httptest; data-run), tracing (hand-written traceparent propagation across two httptest services with nested spans and a fake clock; data-run), expvar (stdlib expvar + runtime/metrics; data-run)}`. Prometheus `client_golang` and OTel SDK as labeled static snippets, or real ext examples if Q2 is approved |
| 4 | 48 | `48-ci-cd` | `ci-pipeline`: push → vet/lint → test -race → build → image → deploy canary 5% → metrics OK → 100% (and a failing check stopping the line) | Taking a team from "deploy from a laptop" to safe automated releases | CI stages for Go (gofmt check, `go vet`, staticcheck or golangci-lint, `go test -race -cover`, govulncheck, build), caching modules and build cache, reproducible builds and `go.sum`, semantic versioning and tags, rolling vs blue-green vs canary, feature flags, database migrations in deploys (expand/contract), rollbacks | `code/48-ci-cd/{canary (deterministic percentage rollout by hashing user ID with FNV; data-test), expandcontract (an in-memory demo of a two-phase column rename that stays compatible with old and new code; data-run)}`. Static GitHub Actions workflow (`code/48-ci-cd/ci.yml`, embedded with `data-src`) and a Makefile figure |
| 5 | 49 | `49-performance` | `escape-alloc`: the same function returning a value (stack) vs a pointer that escapes (heap); a `sync.Pool` handing buffers back; the GC cycle shrinking as allocations drop | Cutting a JSON-heavy service's CPU by 40% from a profile | Measure first (Topic 32), escape analysis (`-gcflags=-m`), preallocation, `strings.Builder`, avoiding `[]byte`↔`string` copies, `sync.Pool` (and when not to use it), struct field ordering and padding, GOGC and GOMEMLIMIT (`debug.SetMemoryLimit`), PGO (`default.pgo`), mutex contention and sharding, `B.Loop` | `code/49-performance/{allocs (testing.AllocsPerRun comparisons; data-test, deterministic), pool, layout (unsafe.Sizeof of reordered structs; data-run)}`. Real `-gcflags=-m` output and benchmark numbers as static figures (as in topic 32). `testdata/` holds nothing |
| 6 | 50 | `50-cli` | `cli-parse`: `argv` → subcommand → FlagSet → validation → run with ctx → exit code; a `--help` branch and a usage error giving exit 2 | Building `linkctl`, an admin CLI for the capstone API | `os.Args`, `flag` and per-subcommand `FlagSet`, usage text, exit-code conventions (0, 1, 2), stdin/stdout/stderr and pipes, signals and context, config precedence (flag > env > file > default), testing CLIs by injecting args and writers, Cobra and urfave/cli (described), distributing binaries (`go install`, GoReleaser) | `code/50-cli/linkctl` (`run(ctx, args []string, stdin io.Reader, stdout, stderr io.Writer) int` with subcommands `shorten`, `stats`, `version`, talking to an `httptest` capstone server), with `linkctl_test.go` (data-test). Cobra as a static snippet unless Q2 is approved |
| 7 | 51 | `51-files-os` | `bufio-pipeline`: file → `bufio.Reader` buffer refills → `Scanner` lines → `io.MultiWriter` to file + hash; then write-temp-then-rename for atomic saves | Processing a 2 GB access log without loading it into memory | `os.Open`/`Create`/`OpenFile` flags and permissions, `io.Reader`/`Writer` composition (`Copy`, `TeeReader`, `MultiWriter`, `LimitReader`), `bufio.Scanner` and its token limit, atomic writes, `fs.FS`, `fs.WalkDir`, `testing/fstest.MapFS`, `embed`, `os/exec` with `CommandContext`, pipes and exit codes, env, temp dirs, `os.Root` (Topic 44), `os.CopyFS` (Go 1.23) | `code/51-files-os/{logstats (Scanner over a generated log, top paths; data-run), atomicwrite, walkfs (fstest.MapFS + embed; data-test), execpipe (exec.CommandContext with timeout and exit codes, using only `sh`/`printf`/`sleep`; data-run)}` |
| 8 | 52 | `52-cloud-native` | `k8s-reconcile`: desired state (replicas: 3) vs observed (1) → controller loop creates pods → a pod dies → the loop heals it | Writing a small operator that keeps tenants' databases provisioned | Containers → Pods → Deployments → Services, probes and graceful termination (Topics 39, 43), ConfigMaps and Secrets, resource requests and limits and their effect on Go (GOMAXPROCS, GOMEMLIMIT), the controller/reconcile pattern, informers and work queues, `client-go` and controller-runtime (described), CRDs and operators, why so much of Kubernetes is written in Go | `code/52-cloud-native/reconcile` (stdlib simulation: desired/observed state, a rate-limited work queue, level-triggered idempotent reconcile, a fake clock; data-run). Static Deployment YAML and labeled `client-go` and controller-runtime snippets. No cluster is contacted |
| 9 | 53 | `53-system-design` | `design-scale`: the capstone shortener growing from 1 instance → LB + N instances → Redis cache → async click queue → sharded DB; each step's bottleneck is highlighted | Interview prompt: "design a URL shortener for 100M links / 10k redirects per second" | A framework (requirements → estimates → API → data model → high-level design → deep dives → trade-offs), back-of-envelope numbers, URL shortener (reusing Topic 45), rate limiter (token bucket vs sliding window, distributed with Redis), notification/chat service (fan-out, WebSockets, presence), consistent hashing, Go-specific strengths (goroutines per connection, bounded worker pools) | `code/53-system-design/{ratelimit (token bucket + sliding-window log with a fake clock; data-test), hashring (consistent hashing with virtual nodes, key movement when a node is added, sorted output; data-run), fanout (notification hub with per-subscriber buffered channels and slow-consumer dropping; deterministic order; data-run)}` |
| 10 | 54 | `54-coding-patterns` | `bfs-grid`: BFS frontier expanding over a grid with a queue, then the same grid solved with DFS recursion, comparing visit orders | Preparing for a Go coding round | Go idioms for interviews (slices as stacks and queues, `map[T]struct{}` sets, `slices`/`maps`/`sort`, `container/heap`, `container/list`, `strings.Builder`, rune handling), patterns: two pointers, sliding window, prefix sums, binary search, BFS/DFS, topological sort, heap top-k, LRU cache, intervals, backtracking; time and space complexity talk | `code/54-coding-patterns/patterns` (one file per pattern, each function with a table-driven test; data-test): `TwoSum`, `LongestUniqueSubstring`, `MergeIntervals`, `SearchRotated`, `ShortestPathGrid`, `CourseOrder`, `TopKFrequent`, `LRUCache`, `ValidParens`, `Permutations` |
| 11 | 55 | `55-gotchas` | `gotcha-nil-interface`: an interface value's (type, value) pair; a nil `*MyErr` stored in `error` makes `err != nil` true | A last-day-before-the-interview revision of every trick question | The classics, each with a runnable demo or a static `testdata/` figure: nil interface vs nil pointer, slice aliasing after `append`, `range` copies values, loop variable semantics (per-iteration since Go 1.22), `defer` argument evaluation, map iteration order and concurrent map writes, shadowed `err`, `for`/`select` with `break`, closed vs nil channels, string bytes vs runes, unexported JSON fields, `time.Time` comparison, copying a `sync.Mutex` (vet), integer overflow and division, method sets (value vs pointer receivers), `recover` only in deferred calls | `code/55-gotchas/{nilinterface, sliceappend, rangecopy, deferargs, shadow, channels, runes, jsonfields, methodsets}` (data-run, each deterministic). `testdata/copylock` with real `go vet` output as a static figure |

- [ ] **Per-topic version checks:** every "since Go 1.x" on these pages is verified (constraint above) and recorded in the ledger line.

### Task 12: `cheatsheet.html`

**Files:**
- Create: `cheatsheet.html`
- Modify: `assets/css/guide.css` (a cheatsheet grid and `@media print` rules), `assets/js/nav-data.js` (`GUIDE_PAGES.cheatsheet = true`), `check.sh` (browser list)

- [ ] **Step 1:** Write the page.
  - One section per Part (0–10), each made of short blocks: a syntax or idiom snippet with a one-line note, plus a link to its topic. Code blocks use the existing highlighter.
  - The snippets are copied from code that compiles. Each block that compiles is backed by `code/cheatsheet/snippets_test.go`, which exercises those snippets (data-test is not shown on the page; the file exists so the snippets can't rot).
  - Top: a "jump to Part" bar. Bottom: a "Go version notes" table listing every version-specific feature used in the guide, each verified.
- [ ] **Step 2:** `./check.sh --browser` → `cheatsheet.html` OK. Take screenshots at 1400px, at 390px and with `--print`. Print shows no sidebar, no blocks split across pages, and fits on paper. Fix the layout until it does.

### Task 13: `interview.html`

**Files:**
- Create: `interview.html`
- Modify: `assets/js/nav-data.js` (`GUIDE_PAGES.interview = true`), `check.sh` (browser list)

**Interfaces:** consumes `window.INTERVIEW_DATA` and `GuideInterview` (Task 1).

- [ ] **Step 1:** Write the page:
  - level filter chips (fresher, mid, experienced), a Part/topic multi-select, and a status filter (all, review again, unmarked);
  - a count line ("128 questions match");
  - **List mode:** questions grouped by topic, collapsible, each with "Know it" and "Review again" buttons.
  - **Quiz mode:** one random question from the current filter. Buttons: "Show answer", "Know it", "Review again", "Next". A progress line reads "Known 37 · To review 12".
  - Filters are reflected in the URL hash so a filtered view can be bookmarked over `file://`. It's keyboard operable: Space shows the answer, K and R mark, N goes to the next question.
- [ ] **Step 2: Browser flow** via `--eval`:
  - choose experienced only → every visible item is experienced;
  - quiz mode, mark one "Review again", reload, choose status "review" → that question is listed.
- [ ] **Step 3:** `./check.sh --browser` → OK. Take screenshots in light and dark mode, and at 390px.

### Task 14: Home page, verification, and finish

- [ ] **Step 1:** `index.html`: add cards for the cheatsheet and interview prep under the roadmap, and show Parts 8–10 in the route. All 55 topics now read as ready.
- [ ] **Step 2:** `./check.sh --browser` → `go test OK`, `ext vet, build, test OK`, `interview data: N questions` (N equals the Q&A total), `site OK`, and all 58 pages OK (index, 55 topics, cheatsheet, interview). Run `GOPROXY=off GOFLAGS=-mod=mod ./check.sh` and a second plain run.
- [ ] **Step 3: Browser flows:**
  - topic 45 → 46 via the pager; 55 has no "Next";
  - marking 50 done shows "… of the 55 topics";
  - search for "multi-stage" → 46, "traceparent" → 47, "LRU" → 54;
  - the sidebar's "Interview prep" link opens `interview.html` from both a topic page and the home page.
- [ ] **Step 4: Greps:**
  - no `data-run` under `testdata/`;
  - the SQL-concatenation grep only matches `VULNERABLE` lines;
  - `docker ps -a --filter name=guide-` and `docker images 'guide-*'` are both empty;
  - no `/Volumes/` or `/Users/` in site output.
- [ ] **Step 5:** Self-review against Review Focus, a Q&A count table for 46–55, the ledger, and a memory update (guide complete).
- [ ] **Step 6:** Report to the user: what was built, check outputs, rulings with costs, deferred minors, and maintenance notes (how to add a topic or Q&A and regenerate).

## Open questions for the user (asked at handoff)

1. **Docker image build (Topic 46).** May I build one temporary image, `guide-shortener`, `FROM scratch`? It would contain the capstone binary, cross-compiled locally, so nothing is pulled from a registry. I'd run it once on 127.0.0.1 to show its size and a `/healthz` response, then delete the container and the image. If not, Topic 46 shows the Dockerfile and explains the size differences without real output.
2. **Downloading Go modules (still declined unless you say otherwise).** OpenTelemetry, Prometheus `client_golang` and Cobra would let Topics 47 and 50 show those libraries running, instead of standard-library equivalents plus labeled snippets. It means fetching them from proxy.golang.org into the module cache. The default is **no**.
