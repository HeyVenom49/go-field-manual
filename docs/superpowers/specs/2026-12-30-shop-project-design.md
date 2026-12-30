# Build the shop + memory aids

Status: approved by the user 2026-12-30.

## Why
The user: "use lame terms so it would be easy to understand and remember",
and "if someone follows those examples, at the end of the guide the user will
have a full production level project to showcase". The reader is a fresher
aiming for a backend Go job. Today each topic has its own one-off examples;
nothing adds up to a repo they could put on GitHub and talk about in an
interview. Text is plain (the 2026-12-30 plain-wording pass), but there is
nothing that makes an idea stick.

## Goals
1. **Memory aids** on every topic: an everyday comparison plus a one-line
   "Remember" for each key idea, added on top of the current text.
2. **One project that grows through the guide**: an online shop backend.
   Every topic ends with a "Build the shop" step that adds one piece. A reader
   who does every step ends with a production-quality backend.
3. **Portfolio-ready result**: README, architecture diagram, API description,
   and a "what I built and why" page to show interviewers.

## Non-goals
- No second full rewrite of the text (user chose aids on top).
- No change to existing examples, code, outputs, Q&A counts or levels.
  The link shortener stays as Topic 45's example.
- No frontend for the shop. It is a backend; the API is the product.
- No real payment provider, real email sending, or real cloud deploy.
  Payments and email go through interfaces with fake implementations.

## Anti-goals (failure even if it "works")
- A step that a reader can't run, or whose code no longer matches what they
  have: they get stuck with no way back.
- An analogy that teaches a wrong fact.
- A toy dressed up as production: no tests, floats for money, oversold
  stock, passwords in plain text, no graceful shutdown.

## Approaches (decided with the user)
- **Project:** shop backend (chosen) vs growing the link shortener (cheaper,
  but a very common portfolio project) vs the user's own idea.
- **Wording:** memory aids on top (chosen) vs another full rewrite aimed at
  non-coders (another 60-topic pass, longer text).
- **How the code is kept:** a checkpoint per Part, 12 in all (chosen) vs one
  per topic, 60 (most exact, heavy and slow to check) vs only the finished
  project (cheapest, but early steps can't be run or tested).

## Memory aids (decided: on top)
- 2–4 per topic, placed right next to the idea they explain (Concept,
  sometimes Gotchas), as `<aside class="hook">`:
  - a picture: one or two sentences of everyday comparison;
  - `<b>Remember:</b>` one line, short enough to say from memory.
- Example (Topic 22): "A channel is a pipe between two goroutines.
  Unbuffered is handing a parcel hand to hand: both people must be there.
  Buffered is a mailbox with room for N parcels." Remember: *no room, no
  send; nothing inside, no receive.*
- Rule: the comparison must not imply anything false. If it has a well-known
  limit, say it in one short clause ("unlike a real mailbox, a closed channel
  still hands out what's inside").
- Style differs from `aside.js-note` so the two never get confused.

## The shop
**Name and module (my call):** `dukaan` ("shop"), module path
`github.com/you/dukaan`. The step for Topic 1 tells the reader to swap in
their own GitHub name.

**What it does by the end:** products and stock, carts, checkout that never
oversells, orders, fake payments with idempotency keys, receipt emails via a
queue, customer login and admin roles, admin CLI, Postgres, Redis cache,
metrics and logs, Docker image, CI pipeline, Kubernetes manifests.

**Money** is whole paise in an `int64` type (`money.Paise`), never floats.

**How it grows (one line per Part; the plan fixes each topic's step):**
| Part | Topics | The shop after this Part |
|---|---|---|
| 0 | 1 | module, `cmd/dukaan` prints its version |
| 1 | 2–12 | price math in paise, discounts and GST, cart as a map, line items as a slice, SKU clean-up, stock change through a pointer |
| 1B | 56–60 | read a catalog CSV, print a receipt with fmt, order times, category tree (recursion), product search, sort by price/name |
| 2 | 13–18 | `catalog`, `cart`, `order`, `money` packages; structs with methods; `Store` and `Payments` interfaces; generic `Page[T]`; iterators over products |
| 3 | 19–20 | domain errors (`ErrOutOfStock`, `ErrNotFound`) wrapped with context; a panic guard |
| 4 | 21–27 | safe concurrent stock reservations, receipt worker pool, payment call with a context timeout, race-free under `-race` |
| 5 | 28–30 | an allocation fix in receipt rendering, measured |
| 6 | 31–33 | table tests, a benchmark, fuzz test for the CSV reader, `make check` |
| 7 | 34–45 | HTTP JSON API, middleware, Postgres store with a checkout transaction (`SELECT … FOR UPDATE`), auth (bcrypt + sessions), config and slog, Redis product cache, receipt queue (outbox table + worker), idempotency keys, retries and a circuit breaker on payments, security headers and rate limits; Topic 45 wires it all into one server |
| 8 | 46–49 | Dockerfile, Prometheus metrics, CI workflow file, a profiled and fixed hot path |
| 9 | 50–52 | admin CLI, catalog import/export files, health probes and Kubernetes manifests |
| 10 | 53–55 | scaling write-up for the shop, a pattern clean-up, a gotchas checklist; README, diagram, API description, "what I built and why" |

Topic 41 (gRPC): the shop doesn't add gRPC (the gRPC module was never
downloaded, Phase 4). Its step is a short design note: where gRPC would fit
(shop ↔ an inventory service) and what would change. My call.

**Storage:** in memory until Topic 37; Postgres then implements the same
`Store` interface. The in-memory store stays for fast tests.

## Checkpoints (decided: per Part)
- `code/shop/part-00`, `part-01`, `part-01b`, `part-02` … `part-10`: twelve
  full copies of the shop as it stands at the end of each Part, in guide
  order (1 → 1B → 2). Each is its own Go module with its own tests.
- **Topic steps inside a Part only add.** A later topic in the same Part may
  add files and functions, not rewrite earlier ones, so every excerpt a step
  shows is still true in that Part's checkpoint. A change to earlier code
  waits for a later Part, and that step says "replace X with Y".
- **Each step gives its test file.** Tests for each topic live in their own
  `_test.go` file. The reader copies the test, writes (or copies) the code,
  and runs the named command. Because they only copy tests up to the current
  topic, a later topic's test never breaks their build.
- **Tests carry forward:** every test file in one checkpoint is in the next,
  unless a step replaces it on purpose (listed in that step).
- Third-party modules come only from what the ext module already has in the
  local cache (pgx, go-redis, Prometheus, Cobra, x/crypto, x/sync, x/time).
  Builds run offline (`GOPROXY=off`). Anything else needs asking.
- Postgres/Redis tests skip unless `DUKAAN_TEST_POSTGRES` / `DUKAAN_TEST_REDIS`
  is set, so `./check.sh` works without Docker.

## The "Build the shop" section
New section `section#build` on every topic, after Gotchas and before
Interview. It contains:
1. one or two sentences: what you add and why the shop needs it;
2. the files to create or change, as code figures embedded from the
   checkpoint by sitekit (same mechanism as today's code figures);
3. the command to run and its expected output (embedded, real);
4. "Stuck? Compare with `code/shop/part-NN`."

## New and changed pages
- `project.html` (new): what the shop is, the architecture diagram, the
  topic → feature map, how to run the final version, and "Explain your
  project in an interview": 10–15 questions with answers about the shop
  (separate from the 651; levels used the same way).
- Home: a short "The shop you build" section linking to `project.html`.
- Final checkpoint has `README.md`, `docs/architecture.svg`,
  `docs/api.md` (every endpoint, request and response), and
  `docs/what-i-built.md`.

## Checks
`./check.sh` gains, for every checkpoint: gofmt, vet, build, `go test
-race` (offline). `sitekit check` gains:
- every topic has `section#build` in the right place, with at least one
  `aside.hook` on the page;
- every checkpoint a step names exists, and every test it names exists there;
- every test file in part N exists in part N+1 unless the next step lists it
  as replaced.
`./check.sh --browser` covers `project.html`.

## Constraints (carried from earlier work)
- Not a git repo: no commits, no `git init` without asking.
- No private paths or personal details in site output.
- No subagents unless the user asks; final review is a self-review.
- Docker: approved 2026-12-30 for temporary `guide-*` Postgres and Redis
  containers (local postgres:17-alpine / redis:7-alpine images, 127.0.0.1,
  `--rm`, stopped after each test run) to test the shop. Never touch the
  user's other containers. No Kubernetes cluster:
  manifests are written and checked by reading, not applied.
- Batches by Part, `./check.sh` after each.

## Left to the builder
Exact endpoint paths and JSON shapes, table schemas, file names inside
packages, wording of each hook and step, the diagram's look (following the
site's existing figures).
