# Go Learning Guide — Design

Date: 2026-12-28 · Status: awaiting approval

## 1. Intent (the why)

The reader is a **fresher aiming for a Go backend developer job**. They know a little JavaScript (not interview-ready) and have never written Go. They want **one guide that is "once for all"**: it teaches from zero to professional, and months later they can reopen it and get back to professional level quickly. Interview readiness is the most important outcome. JavaScript is the next language they plan to learn.

## 2. Goals

- Start from zero (variables, types) even though the reader knows the basics, then go all the way to professional backend topics and Go internals.
- Every topic page has:
  1. **Concept** — plain-language explanation. Short "In JS → In Go" notes where they help.
  2. **Animation** — at least one interactive, steppable visualization (play / pause / step / reset).
  3. **Real-world use case** — how it shows up in a real backend (payments, rate limiter, job queue, etc.).
  4. **Code** — examples shown on the page and also saved as runnable `.go` files.
  5. **Gotchas** — common mistakes.
  6. **Interview Q&A** — 10–20 questions per topic with hidden answers you reveal on click, tagged 🟢 Fresher / 🟡 Mid / 🔴 Experienced.
  7. **Recap** — a quick summary for revision.
- Main track: backend development. Second, smaller track: tools/DevOps (CLIs, OS, Kubernetes basics).
- Works offline and opens by double-clicking `index.html`. No build step, no dependencies, no CDN.

## 3. Non-goals

- Not a JavaScript course (JS appears only as comparison notes).
- No user accounts, server, or online hosting.
- No full DSA course. One page covers coding-round patterns in Go.

## 4. Anti-goals (a failure even if it "works")

- Shallow, generic content that reads like a docs copy. Every topic must explain *why*, not only *what*.
- Code examples that don't compile or that show wrong output.
- Animations that are decorative instead of explaining the mechanism.
- Interview answers that are one-liners with no reasoning. Answers should be what a strong candidate would *say*.
- A generic template look.

## 5. Constraints

- Plain HTML + CSS + vanilla JavaScript. Zero external dependencies (fonts are system stacks, or self-hosted files in the folder).
- Must open from the `file://` protocol, so no `fetch()` of local files and no ES module imports that browsers block over `file://`. Shared content (search index, nav) is loaded through plain `<script>` tags.
- Target Go version: **Go 1.27** (installed locally: go1.27.5). Use modern features where relevant: generics, `for range` over ints and functions, Go 1.22 loop-variable semantics, `net/http` method+path routing patterns, `log/slog`, `errors.Join`, `iter`, `slices`/`maps` packages.
- Every `.go` example must pass `go vet` and run (`go run` / `go test`) before it is considered done.

## 6. Approaches considered

| Approach | Trade-off | Decision |
|---|---|---|
| **A. Plain multi-page HTML/CSS/JS site** | Opens forever with no tooling. More hand-authoring effort per page. | **Chosen by the user.** It best fits "come back again and again". |
| B. Static site generator (Astro/VitePress on Bun) from Markdown | Easier to edit content, but needs Bun to rebuild, and the toolchain can break over years. | Rejected. |
| C. One giant single page | Simplest to open, but slow and unnavigable at 50+ topics. | Rejected. |

## 7. Site structure

```
go-field-manual/
├── index.html                 # Home: roadmap, progress, search, "start here"
├── topics/
│   ├── 01-setup.html ... NN-*.html
├── assets/
│   ├── css/guide.css           # design system
│   ├── js/core.js              # nav, theme, progress, Q&A toggles, copy buttons
│   ├── js/search-index.js      # global search data (window.SEARCH_INDEX = [...])
│   ├── js/nav-data.js          # curriculum list (single source of truth for sidebar/prev/next)
│   └── js/anim/                # one file per animation, built on a small shared stepper
├── code/                       # Go module: runnable examples
│   ├── go.mod
│   └── NN-topic/…/main.go (+ *_test.go where relevant)
├── cheatsheet.html             # one-page revision
├── interview.html              # every Q&A in one place, filterable by level and topic, with "quiz me" mode
└── docs/superpowers/specs/     # this document
```

### Shared site features
- Sidebar with the curriculum, grouped by Part. Prev/next links at the bottom of each page.
- Global search across topic titles, headings and interview questions.
- "Mark as done" per topic, saved in `localStorage`. Progress is shown on the home page.
- Light/dark theme toggle, remembered.
- Copy button on code blocks. Go syntax highlighting via a small hand-written highlighter (no library).
- Interview page: filter by level and topic, "random question" quiz mode, mark questions as "know it / review again".
- Print-friendly CSS, so the cheatsheet can be printed.

### Animation system
- A tiny shared `Stepper` helper: each animation is a list of states (steps). Controls: ▶ play, ⏸ pause, ⏭ step, ⏮ back, ↺ reset, plus a speed control. Each step shows a caption that explains what is happening.
- Rendered with SVG + CSS transitions (Canvas only if needed for many moving items, e.g. the scheduler).
- Respects `prefers-reduced-motion`: it shows the steps without motion.

## 8. Visual identity (direction; details left to the builder)

Concept: **"Engineer's field manual"**, a well-used technical notebook rather than a SaaS docs template.
- Warm off-white "paper" background with near-black ink in light mode. Deep blue-black "night shift" in dark mode.
- One strong accent (a deep teal/cyan, nodding to Go without using the Gopher or Go branding), plus a warm amber for warnings/gotchas.
- Headings in a sturdy grotesque or condensed system font, body in a readable serif or humanist sans, code in monospace.
- Margin notes for "In JS →" comparisons, like annotations in a notebook margin.
- Level tags as small stamps (🟢/🟡/🔴 shapes, also distinguished by text, not only color).
- Must meet WCAG AA contrast and be keyboard navigable.

## 9. Curriculum (~55 topics)

**Part 0 — Start Here**
1. How to use this guide · install Go · `go run/build/mod/fmt/vet` · first program

**Part 1 — Basics**
2. Program structure, packages, `main`
3. Variables, constants, `iota`, zero values, `:=` vs `var`
4. Basic types, conversions, overflow
5. Operators
6. Control flow: `if`, `for` (all forms, range-over-int/func), `switch`, labels
7. Functions: multiple returns, named returns, variadic, first-class funcs, closures
8. `defer` (order, argument evaluation, with loops)
9. Arrays and slices (header, `len`/`cap`, append growth, aliasing). *Key animation.*
10. Maps (hashing, buckets/Swiss tables at a conceptual level, iteration order, nil map)
11. Strings, bytes, runes, UTF-8, `strings.Builder`
12. Pointers (value vs pointer semantics)

**Part 2 — Types & Design**
13. Structs, struct tags, methods, value vs pointer receivers
14. Interfaces (implicit satisfaction, `any`, type assertion/switch, nil-interface gotcha). *Key animation.*
15. Embedding and composition over inheritance
16. Generics (type params, constraints, when NOT to use them)
17. Packages, modules, visibility, project layout, `internal/`
18. Iterators (`iter.Seq`, range-over-func) and the `slices`/`maps` packages

**Part 3 — Errors**
19. Errors as values: sentinel, custom types, wrapping, `errors.Is/As/Join`
20. `panic` / `recover`, and when each is appropriate

**Part 4 — Concurrency** (the heart of Go interviews)
21. Goroutines. *Key animation.*
22. Channels: unbuffered vs buffered, closing, direction. *Key animation.*
23. `select`, timeouts, tickers
24. `sync`: Mutex, RWMutex, WaitGroup (incl. `wg.Go`), Once, Cond, Pool; `sync/atomic`
25. `context`: cancellation, deadlines, values, propagation
26. Patterns: worker pool, pipeline, fan-out/fan-in, semaphore, `errgroup`, rate limiting
27. Race conditions, deadlocks, goroutine leaks, `-race` detector

**Part 5 — Under the Hood**
28. Memory: stack vs heap, escape analysis. *Animation.*
29. Garbage collector (tri-color mark & sweep, GOGC, GOMEMLIMIT). *Animation.*
30. Scheduler: G-M-P model, work stealing, preemption. *Animation.*

**Part 6 — Testing & Quality**
31. Testing: table-driven tests, subtests, `testing/synctest`, fakes vs mocks, `httptest`
32. Benchmarks, profiling with `pprof`, tracing
33. Tooling: `gofmt`, `go vet`, `staticcheck`/`golangci-lint`, `go generate`, build tags

**Part 7 — Backend Engineering** (main track)
34. `net/http` server basics: handlers, ServeMux routing patterns
35. JSON encoding/decoding and REST API design (status codes, validation, pagination)
36. Middleware: logging, recovery, auth, CORS, request IDs
37. Databases: `database/sql` + `pgx`, connection pools, transactions, migrations, `sqlc`, avoiding SQL injection
38. Authentication and authorization: password hashing (bcrypt/argon2), sessions vs JWT, RBAC
39. Configuration, structured logging with `slog`, graceful shutdown
40. Caching with Redis, cache patterns (aside, write-through, stampede)
41. gRPC and Protocol Buffers
42. Messaging: queues and streams (Kafka/NATS/RabbitMQ concepts), idempotency
43. Microservice patterns: health checks, retries with backoff, timeouts, circuit breaker
44. Web security essentials (OWASP top issues from a Go angle)
45. **Capstone:** build a complete REST API (e.g. a URL shortener or task service) end to end, stitching together topics 34–44

**Part 8 — Production**
46. Docker multi-stage builds for Go, small images
47. Observability: metrics (Prometheus), tracing (OpenTelemetry), logs
48. CI/CD and deployment basics
49. Performance tuning: allocations, `sync.Pool`, profiling-driven fixes

**Part 9 — Tools & DevOps Track** (shorter)
50. Building CLIs (`flag`, Cobra)
51. Files, OS, processes (`os`, `io`, `bufio`, `os/exec`)
52. Go in the cloud-native world: Kubernetes concepts, `client-go` intro, operators overview

**Part 10 — Interview Prep**
53. System design with Go: rate limiter, URL shortener, chat/notification service
54. Coding-round patterns in Go (sorting, `container/heap`, maps/sets, two pointers, BFS/DFS)
55. Go gotchas: the classic trick questions in one place

Plus: `cheatsheet.html` and `interview.html` (all Q&A aggregated).

## 10. Delivery in phases

Each phase ends with a review by the user before the next starts.

1. **Phase 1:** site shell + design system + animation stepper + home page + Part 0 and Part 1 (topics 1–12). The user checks look, depth, animations and Q&A quality.
2. **Phase 2:** Parts 2–3 (types, errors).
3. **Phase 3:** Parts 4–5 (concurrency, internals). Heaviest on animations.
4. **Phase 4:** Part 6 + Part 7 (testing, backend) incl. capstone.
5. **Phase 5:** Parts 8–10 + cheatsheet + aggregated interview page.

## 11. Quality checks per phase

- `cd code && go vet ./... && go test ./...` passes. Every example's printed output on the page matches the real run.
- Every page opens over `file://` in a browser with no console errors (checked in a real browser).
- Links: every sidebar/prev/next link resolves.
- Keyboard navigation and reduced-motion mode work.
- Q&A count per topic ≥ 10 with all three levels represented (except the very first setup topic).

## 12. Calls I made (the user can override)

- Go 1.27 as the target version.
- JS comparison notes only where useful, not on every concept.
- "Engineer's field manual" visual direction.
- A shared `code/` Go module instead of one module per example.
- Aggregated interview page with a quiz mode, plus a printable cheatsheet (not requested, but they serve "come back as a professional").
- Five phases, with Phase 1 as the checkpoint for style and depth.

## 13. Left to the builder

Exact colors and fonts within the visual direction. Exact animation designs per topic. Exact wording and examples. Which real-world scenario fits each topic.
