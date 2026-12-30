# Go Learning Guide — Phase 4 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add topics 31–45 to the guide at the Phase 1–3 quality bar: Part 6 "Testing & Quality" and Part 7 "Backend Engineering", including the capstone REST API.

**Architecture:** Same pattern as before: each topic task adds examples under `code/`, one animation under `assets/js/anim/`, one page under `topics/`, and flips `ready: true` in `assets/js/nav-data.js`. Backend topics need two things Phases 1–3 didn't:

- **A second Go module, `code/ext/`**, for third-party libraries (pgx, go-redis, gRPC, x/crypto, x/sync). The main `code/` module stays stdlib-only.
- **`data-test` support in sitekit**, so test output on a page comes from a real `go test` run, just as `data-run` does for programs.

Task 1 builds that infrastructure first.

**Tech Stack:** HTML/CSS/vanilla JS over `file://`, SVG animations, Go 1.27 (go1.27.5), Bun 1.4. Libraries, pinned to versions already in the local module cache so builds work offline:

| Library | Version |
|---|---|
| `github.com/jackc/pgx/v5` | v5.11.0 |
| `github.com/redis/go-redis/v9` | v9.14.1 |
| `google.golang.org/grpc` | v1.83.2 |
| `google.golang.org/protobuf` | v1.36.11 |
| `golang.org/x/crypto` | v0.58.0 |
| `golang.org/x/sync` | v0.24.0 |
| `golang.org/x/time` | v0.16.0 |
| `honnef.co/go/tools` (staticcheck) | v0.8.1 |

Docker (server 29.10.2) has `postgres:17-alpine` and `redis:7-alpine` locally.

**Spec:** `docs/superpowers/specs/2026-12-28-go-learning-guide-design.md`:
- §9 Parts 6–7, topics 31–45.
- §10 Phase 4.
- §11 quality checks, including "`cd code && go vet ./... && go test ./...` passes".

The markup contract and per-topic steps come from `docs/superpowers/plans/2026-12-28-go-guide-phase-1.md` ("Tasks 7–18"). All Phase 2–3 rules still apply.

## Global Constraints

Everything in the Phase 1–3 Global Constraints still applies: examples exit 0, deterministic output, ≥4× timing margins, broken programs get no `data-run`, and version claims are verified. In addition:

- **Depth unchanged.** The user didn't ask for a change after Phase 3, so pages keep the Phase 3 structure and depth.
- **Q&A counts:** ≥12 for the most-asked backend topics (31, 34, 35, 36, 37, 38, 39, 44). ≥10 for 32, 33, 40, 41, 42, 43 and 45. All three levels on every page.
- **Two modules:**
  - `code/` (`module goguide`) stays **stdlib-only**, and everything in it runs in `check.sh`.
  - `code/ext/` (`module goguide/ext`, `replace goguide => ../`) holds third-party code. It is gofmt'd, vetted, built and tested in `check.sh` with `GOPROXY=off GOFLAGS=-mod=readonly`, so builds **never touch the network**.
  - Prefer a stdlib example wherever one teaches the concept (in-memory stores, `httptest`, hand-written circuit breaker). Use `ext` for what genuinely needs a library.
- **Service-backed examples** (Postgres, Redis) can't run in `check.sh`. They get a `data-src` figure (code still checked against the file) and **no `data-run`**. Their output is a static figure captured during the task from a real run against a temporary container. The figure is labeled "output from a real run against `postgres:17-alpine` in Docker", and the command is shown.
  - Containers bind to `127.0.0.1` only, use `--rm`, and are stopped at the end of the task.
  - *(Needs the user's OK. If declined, these figures ship as code only, with no output.)*
- **HTTP examples never print** ports, URLs from `httptest`, `Date` headers or timestamps. `slog` examples drop `time` with `ReplaceAttr`. Request IDs in demos come from a deterministic counter.
- **Test output:** `data-test="NN-slug/pkg"` runs `go test -count=1 -v .` in that package directory. Normalization removes exactly two things, durations on `--- PASS/FAIL/SKIP` lines and the time on the final `ok` line, and the page says "durations removed". A failing test fails the embed.
  - Deliberately failing tests and deliberately `vet`-failing code live under a `testdata/` directory, which `go test`/`go vet ./...` ignore. They are shown with `data-src` plus a static real-run output figure.
- **Machine-dependent output** (benchmarks, pprof, coverage percentages, fuzzing) is a static figure from a real run, labeled as such, as with `gctrace` in Phase 3.
- **No code generation tools are installed.** `protoc` isn't available. *(Ruling: gRPC examples register a hand-written `grpc.ServiceDesc` with a JSON codec over `bufconn`, which is real gRPC with no ports and no `protoc`. Protobuf's wire format is taught with `google.golang.org/protobuf/encoding/protowire`. The `.proto` file, the `protoc` command and the shape of generated code appear as static figures labeled "not compiled by the guide". Cost: readers don't run generated code. Installing `protoc` would need the user's approval.)* There is no JWT library in the cache, so tokens are taught with a stdlib HMAC-SHA256 implementation, and `golang-jwt` usage is a static labeled figure (the same ruling as errgroup in Phase 3).
- **Security examples:** every vulnerable snippet starts with a `// VULNERABLE:` comment and sits directly next to its fix. Password hashing names its parameters (bcrypt cost, argon2id params).
- **Version facts already verified** in `$GOROOT/api`:

  | API | Go version |
  |---|---|
  | `Request.PathValue` | 1.22 |
  | `sql.Null[T]` | 1.22 |
  | `log/slog` | 1.21 |
  | `slog.DiscardHandler` | 1.24 |
  | `T.Context`, `B.Loop`, `T.Chdir` | 1.24 |
  | `crypto/rand.Text` | 1.24 |
  | `crypto/pbkdf2`, `crypto/hkdf` | 1.24 |
  | `os.Root` | 1.24 |
  | `http.CrossOriginProtection` | 1.25 |
  | `testing/synctest` | 1.25 (`synctest.Sleep` added in 1.27) |
  | `trace.FlightRecorder` | 1.25 |
  | `encoding/json/v2` (and `jsontext`) | public in 1.27 |
  | `signal.NotifyContext` | 1.16 |

  Behavior claims must be verified by running: the json `omitzero` tag, json/v2 default differences, the go.mod `tool` directive, and staticcheck working offline.

## Review Focus

1. **Static outputs drifting from code.** A Postgres/Redis figure was captured, then the code was edited. → Capture the output in the *last* step before the ledger line, and re-run whenever the source changes. The ledger records the image tag.
2. **Network access during builds.** A missing transitive dependency makes `check.sh` try to download. → Task 1 verifies `GOPROXY=off go build ./... && go test ./...` in `code/ext` before any topic uses it. If a module is missing, stop and ask (see the open question).
3. **Normalization hiding failures.** A `data-test` regex that strips too much could hide a FAIL. → A Task 1 test asserts that a failing package makes `embed` return an error, and that only durations are removed.
4. **Readers copying insecure code.** → The `// VULNERABLE:` rule above. Topic 44 and the capstone are checked for SQL built by string concatenation (`grep -n 'Sprintf("SELECT\|"SELECT .*" +'` must match only lines marked VULNERABLE).
5. **The capstone contradicting earlier advice.** → Task 16 has a checklist step: context passed down, timeouts on `http.Server`, wrapped errors, `slog`, graceful shutdown, tests with `httptest`. Each item is cross-linked to its topic from the capstone page.

---

### Task 1: Infrastructure — nested module support, `data-test`, `code/ext`, `check.sh`

**Files:**
- Modify: `tools/sitekit/check.go` (`goRun`, output loop), `tools/sitekit/embed.go` (output replacement)
- Test: `tools/sitekit/embed_test.go`, `tools/sitekit/check_test.go`, new fixtures under `tools/sitekit/testdata/`
- Create: `code/ext/go.mod`, `code/ext/go.sum`, `code/ext/doc.go` (package comment only)
- Modify: `check.sh`

**Interfaces:**
- Produces: `func (c *checker) goRun(pkg string) (string, error)`, which now runs `go run .` with `Dir = code/<pkg>`, so it works for packages in `code/ext/...`.
- Produces: `func (c *checker) goTest(pkg string) (string, error)`, which runs `go test -count=1 -v .` in `code/<pkg>` and returns the normalized stdout. A non-zero exit returns an error with stderr and stdout.
- Produces: `func normalizeTest(out string) string`, which strips `regexp.MustCompile(` \(\d+(\.\d+)?s\)`)` on `--- ` lines and rewrites `^ok  \t(\S+)\t\S+$` to `ok  \t$1`.
- Produces the markup `<pre class="output" data-test="NN-slug/pkg"></pre>`, handled exactly like `data-run` (embed fills it, check compares it, `data-output="illustrative"` skips the comparison).

- [ ] **Step 1: Write failing tests** in `tools/sitekit/embed_test.go`:
  - `TestEmbedRunsNestedModulePackage`: fixture `code/go.mod` (`module demo`) plus `code/ext/go.mod` (`module demo/ext`) with `ext/hello/main.go` printing `from ext`. A page figure with `data-run="ext/hello"` → the embedded output equals `from ext`.
  - `TestEmbedTestOutput`: fixture `code/01-demo/adder/adder.go` plus `adder_test.go` (`TestAdd` with subtests `small` and `big`) and `data-test="01-demo/adder"`. The embedded output equals exactly:
    ```
    === RUN   TestAdd
    === RUN   TestAdd/small
    === RUN   TestAdd/big
    --- PASS: TestAdd
        --- PASS: TestAdd/small
        --- PASS: TestAdd/big
    PASS
    ok  	demo/01-demo/adder
    ```
  - `TestEmbedFailsOnFailingTest`: the same fixture with a failing assertion → `embed` returns an error containing `01-demo/adder`.
  - `TestNormalizeTestKeepsFailLines`: `normalizeTest("--- FAIL: TestX (0.01s)\nFAIL\n")` == `"--- FAIL: TestX\nFAIL\n"`.

  In `check_test.go`, `TestCheckFlagsStaleTestOutput`: editing the embedded test output makes `check` report "output differs for 01-demo/adder".
- [ ] **Step 2:** `cd tools && go test ./sitekit/` → the five new tests FAIL (nested run: "main module does not contain package"; `data-test` not handled).
- [ ] **Step 3:** Implement `goRun` (Dir change), `goTest` and `normalizeTest`. Make the output regexes in embed and check accept `data-run` or `data-test`.
- [ ] **Step 4:** `cd tools && go test ./...` → all pass. `./check.sh` → `site OK`, with all 30 existing pages unchanged (`embedded 136`).
- [ ] **Step 5:** Create `code/ext/go.mod`:
  - `module goguide/ext`, `go 1.27`;
  - `require` the pinned versions from the Tech Stack;
  - `replace goguide => ../`.

  Then `cd code/ext && GOPROXY=off go mod tidy` with one throwaway import per library in `doc.go`'s sibling `deps_test.go`, so tidy keeps them. Expected: exits 0 and writes `go.sum`. If it fails for a missing module, stop and ask the user (open question 2).
- [ ] **Step 6:** Add to `check.sh` after "Go examples":
  ```sh
  echo "== Go tests";  (cd code && out=$(go test -count=1 ./... 2>&1) || { echo "$out"; exit 1; }; echo "go test OK")
  echo "== ext module"; (cd code/ext && export GOPROXY=off GOFLAGS=-mod=readonly && go vet ./... && go build ./... && out=$(go test -count=1 ./... 2>&1) || { echo "$out"; exit 1; }; echo "ext vet, build, test OK")
  ```
- [ ] **Step 7:** `./check.sh` → new lines `go test OK` and `ext vet, build, test OK`, then `site OK`. Ledger line.

### Tasks 2–16: Topic pages 31–45

Each topic is one task with the Phase 1 Steps 1–6 plus the Phase 2–3 additions:
- Step 2 runs each runnable example 5 times.
- Screenshot two animation steps and review them before the ledger line.

Service-backed tasks add a final capture step:

1. `docker run --rm -d --name guide-pg -p 127.0.0.1:55432:5432 -e POSTGRES_PASSWORD=guide postgres:17-alpine` (or `guide-redis` on `127.0.0.1:56379` with `redis:7-alpine`).
2. Run the examples and paste the trimmed output into static figures.
3. `docker stop guide-pg`.

| Task | # | Slug | Animation | Real-world use case | Must-cover themes | Where code lives |
|---|---|---|---|---|---|---|
| 2 | 31 | `31-testing` | `test-table`: table rows flowing through one function as subtests; one row failing with a clear message; a fake replacing a real dependency | Testing a discount-calculation service and its HTTP handler without a database | `testing` basics, table-driven tests and subtests, `t.Helper`, `t.Parallel`, `t.Cleanup`, `T.Context` (1.24), `httptest` (recorder and server), fakes vs mocks via small interfaces, golden files, `testing/synctest` for time-based code (1.25; `synctest.Sleep` 1.27), fuzzing (`go test -fuzz`, static output), coverage (`-cover`, static), test naming and black-box `_test` packages | `code/31-testing/…` with `data-test`; a failing-test demo under `testdata/` with static output |
| 3 | 32 | `32-benchmarks-profiling` | `pprof-flame`: stack samples stacking into a flame graph; the widest frame being the hot spot | Finding why a JSON endpoint uses 40% CPU and fixing it, proven by a benchmark | `B.Loop` (1.24) vs `b.N`, `-benchmem`, `b.ReportAllocs`, comparing with benchstat (described), CPU/heap/alloc profiles via `go test -cpuprofile` and `net/http/pprof`, `go tool pprof -top/-list` (real static output), block and mutex profiles, `runtime/trace` and `FlightRecorder` (1.25), PGO (`default.pgo`) | `code/32-…`; benchmark, pprof and trace outputs static from real runs |
| 4 | 33 | `33-tooling` | `toolchain-pipeline`: one source file passing through gofmt → vet → staticcheck → build → test, each catching a different bug | A team's pre-commit and CI checks | `gofmt`/`goimports`, `go vet` analyzers (real output from a buggy file in `testdata/`), staticcheck via the go.mod `tool` directive (`go tool staticcheck`, verify offline) or a static figure, golangci-lint (described), `go generate` with an in-repo generator, build tags and file suffixes (`//go:build`), `go mod tidy/why/graph`, `govulncheck` (described), `go doc`, `go env` | `code/33-tooling/…`; `vet` and staticcheck outputs static |
| 5 | 34 | `34-http-server` | `mux-routing`: requests matched against `ServeMux` patterns; most specific wins; method mismatch → 405; trailing-slash subtree | A product catalogue API's routes | `http.Handler`/`HandlerFunc`, ServeMux patterns with methods and wildcards (1.22), `PathValue`, precedence and conflicts, 404 vs 405, `http.Server` timeouts (Read/ReadHeader/Write/Idle) and why the defaults are dangerous, `MaxBytesReader`, handler goroutine-per-request, `httptest` | `code/34-…` (stdlib, httptest) |
| 6 | 35 | `35-json-rest` | `json-roundtrip`: a struct field by field becoming JSON (tags, `omitempty`/`omitzero`, renamed, skipped) and back, with an unknown field rejected | Designing an orders API: errors, pagination, validation | `encoding/json` tags, `omitempty` vs `omitzero` (verify), `DisallowUnknownFields`, streaming `Decoder`, numbers (`UseNumber`), custom `MarshalJSON`, `encoding/json/v2` in 1.27 and its default differences (verify by running), REST: resource naming, methods and idempotency, status codes, problem details (RFC 9457) errors, validation, cursor vs offset pagination, idempotency keys, versioning | `code/35-…` (stdlib) |
| 7 | 36 | `36-middleware` | `middleware-onion`: a request travelling in through request ID → logging → recovery → auth → handler, and the response travelling out | Adding request IDs, access logs, panic recovery and CORS to an API | `func(http.Handler) http.Handler`, chaining and order, status-capturing `ResponseWriter` wrapper + `Unwrap` / `http.ResponseController`, recovery, request ID in context, auth, CORS and preflight, `http.TimeoutHandler`, rate limiting per client, `http.CrossOriginProtection` (1.25) | `code/36-…` (stdlib) |
| 8 | 37 | `37-databases` | `db-pool`: request goroutines borrowing connections from a pool; waiting when it's exhausted; a transaction holding one connection until commit or rollback | Order checkout writing an order and decrementing stock atomically | `database/sql` model (`*sql.DB` is a pool), `QueryContext`/`QueryRowContext`/`ExecContext`, `rows.Close`/`rows.Err`, `sql.ErrNoRows`, `sql.Null[T]` (1.22), pool settings, transactions and isolation levels, `SELECT … FOR UPDATE`, pgx v5 native + `pgxpool`, migrations (embedded SQL files with a tiny migrator), sqlc (static, described), SQL injection and placeholders, N+1 queries | `code/ext/37-databases/…`; outputs static from postgres:17-alpine; stdlib parts (pool settings, `sql.Null`) explained |
| 9 | 38 | `38-auth` | `auth-flow`: register → hash; login → compare → issue token; request with token → verify → role check → 403 vs 200 | Login and admin-only endpoints for an internal tool | Hashing vs encryption, bcrypt (cost) and argon2id (params) via x/crypto, `crypto/pbkdf2` (1.24), constant-time comparison, sessions (server-side, cookie flags HttpOnly/Secure/SameSite) vs JWT (structure, HS256 vs RS256, `alg` pinning, expiry, revocation), refresh tokens, RBAC middleware, 401 vs 403, `crypto/rand.Text` (1.24) for tokens, OAuth2/OIDC (described) | `code/ext/38-auth/…` for bcrypt/argon2; stdlib HMAC JWT in `code/38-auth/…`; `golang-jwt` static |
| 10 | 39 | `39-config-logging` | `graceful-shutdown`: SIGTERM → stop accepting → drain in-flight requests → close DB → exit, with a deadline | Zero-downtime deploys on Kubernetes | Config from env/flags (12-factor), validation at startup, `log/slog` (levels, JSON handler, attributes, `With`, context, `ReplaceAttr`, `DiscardHandler` 1.24), what not to log (secrets, PII), `signal.NotifyContext`, `http.Server.Shutdown` vs `Close`, shutdown ordering and timeouts, readiness flip before shutdown | `code/39-…` (stdlib; the shutdown demo signals itself) |
| 11 | 40 | `40-caching-redis` | `cache-aside`: miss → DB → set with TTL; hit; 100 concurrent misses collapsing into one DB call with singleflight | Caching product pages that were hammering Postgres | Cache-aside, write-through, write-behind, TTLs and invalidation, stampede/thundering herd (`singleflight`, jittered TTLs), go-redis v9 basics (`Get`/`Set`/`redis.Nil`/pipelines), serialization, in-process vs distributed cache, consistency trade-offs, Redis as a rate limiter | Stdlib TTL cache + singleflight demo in `code/ext/40-…` (x/sync); go-redis examples with static output from redis:7-alpine |
| 12 | 41 | `41-grpc` | `grpc-call`: client stub → protobuf bytes (field number + wire type + varint) → HTTP/2 stream → server handler → response; one streaming RPC | Internal service-to-service calls between orders and inventory | Protobuf (field numbers, wire format via `protowire`, backward compatibility rules), `.proto` and `protoc` codegen (static), unary vs server/client/bidi streaming, deadlines and metadata, status codes (`codes.NotFound` etc.), interceptors, gRPC vs REST, grpc-gateway (described) | `code/ext/41-grpc/…`: protowire demo + hand-written `ServiceDesc` over `bufconn` (see ruling) |
| 13 | 42 | `42-messaging` | `queue-delivery`: producer → broker → consumer; ack; a crash before ack causing redelivery; the idempotency key turning the duplicate into a no-op | Sending payment receipts reliably after checkout | Queues vs streams (RabbitMQ, Kafka, NATS concepts), at-most/at-least/exactly-once, idempotent consumers, ordering and partitions, consumer groups, dead-letter queues, retries with backoff, the transactional outbox pattern, backpressure | Stdlib in-process broker demo in `code/42-…`; Redis Streams consumer group in `code/ext/42-…` with static output |
| 14 | 43 | `43-microservice-patterns` | `circuit-breaker`: closed → failures accumulate → open (fail fast) → half-open probe → closed again | A checkout service protecting itself from a flaky recommendations service | Liveness vs readiness checks, timeouts everywhere, retries with exponential backoff + jitter (and only for idempotent calls), retry budgets, circuit breaker (hand-written), bulkheads, rate limiting, service discovery and config (described), API gateway, distributed tracing preview (Phase 5) | `code/43-…` (stdlib, httptest) |
| 15 | 44 | `44-web-security` | `owasp-attack`: a malicious input hitting string-concatenated SQL vs a parameterized query; the same with HTML via `html/template` escaping | Fixing findings from a security review of the API | OWASP Top 10 from a Go angle: injection (SQL, command via `os/exec`), XSS (`html/template` contexts), CSRF (`http.CrossOriginProtection` 1.25, SameSite), SSRF, path traversal (`os.Root` 1.24), broken access control (IDOR), secrets handling, TLS config, security headers, rate limiting and request-size limits, `crypto/rand` vs `math/rand`, timing attacks, `govulncheck` | `code/44-…` (stdlib); SQL injection demo statically paired with topic 37's Postgres run |
| 16 | 45 | `45-capstone` | `capstone-request`: one `POST /api/links` request traced through middleware → handler → service → store and back, then the redirect | **Link shortener API**, chosen over a task service because topic 53 (system design) reuses it | See below | `code/45-capstone/…` (stdlib, in-memory store) + `code/ext/45-capstone/pgstore` (Postgres store, same interface) |

**Task 16 detail (capstone):**

- **Layout:**
  - `code/45-capstone/cmd/shortener/main.go` (wiring, config from env, `slog`, `http.Server` with timeouts, graceful shutdown);
  - `internal/link` (domain type, `Service`, validation, `Store` interface, errors);
  - `internal/httpapi` (routes, handlers, JSON errors as problem details, middleware: request ID, logging, recovery, rate limit, API-key auth for DELETE);
  - `internal/memstore` (thread-safe store);
  - tests at each layer (table-driven, `httptest`, a fake store);
  - `code/45-capstone/demo/main.go`, which runs a scripted session against an `httptest.Server` and prints deterministic results.
- **Endpoints:**
  - `POST /api/links` (create; optional custom alias; 201, 400 or 409);
  - `GET /{code}` (302 redirect, counts the hit);
  - `GET /api/links/{code}` (stats);
  - `DELETE /api/links/{code}` (API key required, 204);
  - `GET /healthz` and `GET /readyz`.
- **Page:**
  - architecture diagram, then a walkthrough of each file with `data-src` figures;
  - the demo output (`data-run`) and the test output (`data-test`);
  - the Postgres store with static output from a real run;
  - a static Dockerfile figure (Phase 5 covers Docker);
  - a "how to extend it" list;
  - ≥10 Q&As phrased as interview project-defense questions ("Why an interface for the store?", "How would you scale redirects?").
- **Checklist step** (Review Focus 5): every item is applied and cross-linked: context propagation (25), server timeouts (34), error wrapping and sentinels (19), `slog` (39), graceful shutdown (39), middleware order (36), tests (31), no string-built SQL (37, 44).

### Task 17: Phase 4 verification

- [ ] **Step 1:** `./check.sh --browser` → `go test OK`, `ext vet, build, test OK`, `site OK`, and `index.html` plus topics 01–45 `OK`.
- [ ] **Step 2:** Run it with networking blocked for Go (`GOPROXY=off GOFLAGS=-mod=mod ./check.sh`) → same result (Review Focus 2). Run `./check.sh` a second time for flakiness.
- [ ] **Step 3:** Browser flows:
  - the topic 30 pager → 31, and 45's "Next" is absent;
  - marking 40 done shows "… of the 45 topics" on home;
  - searching "middleware" lands on 36, and "graceful shutdown" lands on 39.
- [ ] **Step 4:** Grep checks:
  - no `data-run` on files under `testdata/`;
  - SQL-concatenation grep (Review Focus 4) matches only `VULNERABLE` lines;
  - no `docker` container named `guide-*` left running (`docker ps --filter name=guide-`).
- [ ] **Step 5:** Self-review against Review Focus; Q&A count table; ledger; update the memory status.
- [ ] **Step 6:** Report to the user: what was built, check outputs, rulings with costs, deferred minors, and the next step (Phase 5: production, tools track, interview prep, cheatsheet, aggregated interview page).

## Open questions for the user (asked at handoff)

1. May the build start temporary Docker containers from the images already on this machine (`postgres:17-alpine`, `redis:7-alpine`)? They would bind to localhost, be removed when stopped, and exist only to capture real output for topics 37, 40, 42 and 45. If not, those examples ship as compiled code without output.
2. If `GOPROXY=off go mod tidy` in Task 1 finds a dependency missing from the cache, may it be downloaded once from `proxy.golang.org`? If not, that library's examples become static figures.
