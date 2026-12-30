# Go Learning Guide — Phase 2 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add topics 13–20 (Part 2 "Types & Design" and Part 3 "Errors") to the guide, in the same format and quality bar as topics 1–12.

**Architecture:** No new infrastructure. Phase 1 built the site shell, design system, animation stepper, search, `sitekit` (check / embed / index) and `check.sh`. Each Phase 2 task adds example programs under `code/`, one animation under `assets/js/anim/`, one page under `topics/`, and flips the topic to `ready: true` in `assets/js/nav-data.js`.

**Tech Stack:** Unchanged from Phase 1: HTML/CSS/vanilla JS over `file://`, SVG animations, Go 1.27 (local go1.27.5, stdlib only), Bun 1.4 for JS tests.

**Spec:** `docs/superpowers/specs/2026-12-28-go-learning-guide-design.md` (§10: Phase 2 = Parts 2–3). The Phase 1 plan `docs/superpowers/plans/2026-12-28-go-guide-phase-1.md` defines the markup contract and per-topic steps this plan reuses.

## Global Constraints

Everything in the Phase 1 plan's Global Constraints still applies. In short:
- Works over `file://`, with zero runtime dependencies, no modules, no fetch.
- Go 1.27 idioms. Every example passes `gofmt -l` (empty), `go vet`, and runs. Page output must equal real `go run` output, filled in by `sitekit embed`.
- Sections, in order: `concept`, `animation`, `use-case`, `code`, `gotchas`, `interview`, `recap`.
- **≥10 Q&As per topic, with all three levels present. Topics 14 (interfaces) and 19 (errors) get ≥12**, because they are the most-asked backend interview areas.
- At least one `In JS →` aside per topic.
- Backend-flavored examples (users, orders, payments, HTTP handlers, repositories), not `foo/bar`.
- The folder is not a git repo. Each task ends with a checkpoint, not a commit.

New rules for Phase 2:
- **An example must exit with status 0.** `sitekit embed` fails on a non-zero exit. Programs that demonstrate panics recover them. To show what an *unrecovered* crash prints, use a static `<figure class="code"><pre><code class="language-sh">` block (no `data-src`), trimmed to the meaningful lines and introduced as "trimmed output from a real run". Don't use made-up addresses.
- **Link only to topics that are `ready: true`.** The link check fails on a missing file. Mention later topics as plain text ("Topic 25").
- **Multi-package examples** (topic 17) live inside the existing `goguide` module, e.g. `code/17-packages-modules/layout/internal/...`. Show `go.mod` and `go.work` file contents as static figures.

## Review Focus

1. **Non-deterministic output.** Map iteration, goroutines and `%p` addresses produce output that changes between runs, so `check` fails or, worse, sometimes passes. → Sort map keys, and avoid printing addresses or timing. Run each example twice in Step 2 and compare.
2. **Panic and crash output.** Topic 20's examples recover every panic, and crash output appears only as static trimmed figures (rule above).
3. **Iterators that ignore `yield`'s result.** A range-over-func iterator that keeps calling `yield` after it returns false panics at run time. Topic 18 must show the correct `if !yield(v) { return }` pattern, and one example must `break` early to prove it.
4. **Nil interface holding a typed nil pointer.** `var p *MyErr = nil; var err error = p; err != nil` is true. Topics 14 and 19 must both show this with real output, since it's the most-asked Go gotcha in interviews.
5. **Version-specific claims.** Statements like "since Go 1.2x" must be checked against go1.27.5 (run it) or left unversioned. Examples: generic type aliases (1.24), `errors.AsType` (if present), `omitzero`.

---

### Tasks 1–8: Topic pages 13–20

Each topic is one task, with Steps 1–6 exactly as in the Phase 1 plan ("Tasks 7–18"). Two additions:
- **Step 2:** run every example twice and compare the outputs (Review Focus 1).
- **Step 6:** take a browser screenshot of the animation mid-sequence and fix any overlap before the ledger line, as done in Phase 1.

| Task | # | Slug | Animation (`data-anim`) | Real-world use case | Must-cover interview themes |
|---|---|---|---|---|---|
| 1 | 13 | `13-structs-methods` | `method-receivers`: calling a value-receiver method copies the struct (the edit is lost), a pointer receiver edits the original; method sets (`T` vs `*T`) | An `Order` domain type with `Total()` (value receiver) and `AddItem()` (pointer receiver); JSON struct tags on an API response | Struct literals and zero values, anonymous structs, comparison, tags (`json:"name,omitempty"`, `omitzero`), value vs pointer receivers and when to use each, method sets, constructors (`NewX`), field alignment and padding (experienced) |
| 2 | 14 | `14-interfaces` | `iface-pair` (key): an interface value as a (type, value) pair; assigning concrete types; type assertion; the typed-nil-pointer ≠ nil gotcha | A `PaymentGateway` interface with Stripe and fake implementations; swapping in the fake for tests; `io.Reader`/`io.Writer` composition | Implicit satisfaction, small interfaces ("accept interfaces, return structs"), `any`, assertion with comma-ok, type switch, nil-interface gotcha, interface embedding, `Stringer`/`error`, compile-time check `var _ I = (*T)(nil)`, internals (itab, dynamic dispatch cost), where to define interfaces (consumer side) — **≥12 Q&As** |
| 3 | 15 | `15-embedding` | `embed-promote`: an embedded struct's fields and methods promoted to the outer type; shadowing by an outer method; it's composition, not inheritance (no polymorphism through the embedded type) | A `BaseModel{ID, CreatedAt}` embedded in `User`/`Order`; wrapping `http.ResponseWriter` to record status codes (middleware) | Embedding vs inheritance, promotion rules, name conflicts and ambiguity, embedding interfaces in structs (partial implementation / decorator), embedding pointers, exposing `sync.Mutex` by embedding (why not to) |
| 4 | 16 | `16-generics` | `generic-instantiate`: one `Map[T, U]` definition instantiated for `int→string` and `User→ID`; constraint checking that rejects a type at compile time | A generic `Paginate[T]` / `Result[T]` API response and a typed in-memory `Cache[K comparable, V any]` | Type parameters, constraints (`any`, `comparable`, `cmp.Ordered`, union `~int \| ~string`), type inference, generic types and methods (methods can't have their own type params), when NOT to use generics (prefer interfaces for behavior), implementation (GC shape stenciling, dictionaries), generic type aliases |
| 5 | 17 | `17-packages-modules` | `module-graph`: module → packages → files; `internal/` import allowed and denied; `go.mod` require graph with Minimal Version Selection picking versions | Laying out a service: `cmd/api`, `internal/order`, `internal/platform/db`; adding a dependency and upgrading it | Package vs module, `go.mod`/`go.sum` (checksum, not a lock file), MVS, semantic import versioning (`/v2`), `internal/`, visibility, `replace`, workspaces (`go.work`), vendoring, `go mod tidy`, avoiding `utils` packages, import cycles and how to break them |
| 6 | 18 | `18-iterators` | `iter-yield`: range-over-func calling `yield` for each element; the loop body running inside `yield`; `break` making `yield` return false so the iterator stops; pull iterators | Streaming paginated API results / DB rows through an `iter.Seq[Order]` without loading all of them; filtering with `slices`/`maps` helpers | `iter.Seq`/`Seq2`, range-over-func semantics, respecting `yield`'s false return (Review Focus 3), `iter.Pull` and when you need it, `slices.Collect`/`Sorted`/`Values`/`All`, `maps.Keys`, `slices.SortFunc`/`BinarySearch`/`Contains`/`Index`, iterator vs channel for streaming (cost), defer and cleanup inside iterators |
| 7 | 19 | `19-errors` | `error-wrap-chain` (key): wrapping with `%w` building a chain; `errors.Is` walking the chain to a sentinel; `errors.As` finding a typed error; `errors.Join` branching | Repository → service → HTTP handler: `ErrNotFound` sentinel mapped to 404, a `ValidationError` type mapped to 400, everything else logged and turned into a 500 | Errors as values, `if err != nil` style, sentinel vs custom types vs opaque errors, `%w` vs `%v` (exposing vs hiding), `Is`/`As`/`Join`/`Unwrap() []error`, the typed-nil error gotcha (Review Focus 4), adding context without stutter, when to log vs return (once), error types as public API, `panic` isn't for errors — **≥12 Q&As** |
| 8 | 20 | `20-panic-recover` | `panic-unwind`: panic unwinding the stack and running defers LIFO; `recover` in a deferred func stopping it; a panic in another goroutine crashing the whole program | HTTP middleware that recovers handler panics, logs a stack trace and returns 500; why a goroutine you start must recover itself | When to panic (programmer bugs, impossible states, `Must*` init helpers) vs return an error, recover only works in a deferred call in the same goroutine, re-panicking, runtime errors (nil map, index out of range, nil deref), `net/http`'s built-in recovery, `log/slog` + `debug.Stack()`, fatal errors that can't be recovered (concurrent map writes, out of memory), `os.Exit` skips defers |

---

### Task 9: Phase 2 verification

- [ ] **Step 1:** `./check.sh --browser`. Expected: bun tests 0 fail; gofmt/vet/build clean; sitekit tests ok; embed and index succeed; `site OK`; all of `index.html` and topics 01–20 report `OK` with no console errors.
- [ ] **Step 2:** Browser flows (the same eval script as Phase 1): mark topic 16 done, and the home page reads "… of the 20 topics written so far"; searching "errors.Is" lands on topic 19; the pager on topic 12 now links to topic 13, and topic 20 links to nothing beyond it.
- [ ] **Step 3:** Self-review against this plan's Review Focus list; ledger `Final review: …`.
- [ ] **Step 4:** Report to the user: what was built, check outputs, rulings with costs, deferred minors, and a question on style and depth before Phase 3 (concurrency and internals, the heaviest on animations).
