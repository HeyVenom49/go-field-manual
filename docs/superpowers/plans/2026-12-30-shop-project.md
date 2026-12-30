# Build the shop (dukaan) + memory aids Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Every topic gets 2–4 memory aids and a tested "Build the shop" step; a reader who follows all 60 steps ends with `dukaan`, a production-quality Go shop backend with portfolio docs.

**Architecture:** Twelve checkpoint modules `code/shop/part-NN` hold the shop as it stands after each Part. Topic pages show each step as whole files (embedded from the checkpoint, as today) or as "add these lines" snippets that sitekit verifies against the checkpoint. `./check.sh` builds and tests every checkpoint; `./check.sh --db` also runs the Postgres/Redis tests in temporary Docker containers.

**Tech Stack:** Go 1.27; standard library through Part 6; from Part 7 only modules already in the local cache (pgx/v5 v5.11.0, go-redis/v9 v9.14.1, prometheus/client_golang v1.25.0, cobra v1.10.2, x/crypto v0.58.0, x/sync v0.24.0, x/time v0.16.0, same versions as `code/ext/go.mod`); static HTML/CSS/JS site; sitekit (Go) and bun for checks.

**Spec:** `docs/superpowers/specs/2026-12-30-shop-project-design.md`

## Global Constraints

- Module path in every checkpoint: `module github.com/you/dukaan`, `go 1.27`. Binary name `dukaan`; admin CLI `dukaanctl`.
- Money is `money.Paise` (`int64` whole paise), never floats. Rounding is half up, away from zero for negatives.
- Builds run offline: `GOPROXY=off`. No module that is not already in the cache. Anything else: stop and ask.
- Docker: only `guide-shop-pg` (postgres:17-alpine) and `guide-shop-redis` (redis:7-alpine), `--rm`, bound to 127.0.0.1, stopped after each `--db` run. Never touch other containers. No image build (golang/distroless images are not local and downloads are not approved): the Dockerfile is written and reviewed, not built.
- No Kubernetes cluster contact: manifests are written and read, never applied.
- Not a git repo: no commits, no `git init`. Ignore every "commit" step; the ledger is the record.
- Existing examples, code, outputs, Q&A counts (651) and levels do not change. The link shortener stays as Topic 45's example.
- Wording follows `docs/superpowers/specs/2026-12-30-plain-wording-design.md` (short sentences, explain each term once, "you").
- A memory aid's comparison must not imply anything false; a known limit gets one short clause.
- No `/Volumes/` or `/Users/` paths or personal details in site output or checkpoints.
- No subagents (user's rule); the final review is a self-review and the ledger says so.
- Scratchpad: `/private/tmp/claude-501/s/646662710678/scratchpad` (`$SP`), never /tmp.

## Rules for steps (apply to every Part task)

1. **Inside one Part, steps only add.** A later topic in the same Part may add files, and add lines to a file an earlier topic of that Part created, but never change or remove lines. Changes to earlier code happen in a later Part, and that step says what to replace and why.
2. **Figures.** A file that only one topic in the Part touches is shown whole: `<figure class="code" data-src="shop/part-NN/path">` (embedded by sitekit). A file that several topics in the Part touch is shown as hand-written snippets: `<figure class="code" data-in="shop/part-NN/path">`. The first snippet is the file's starting content; later ones are "add these lines", with the prose saying where they go. A line that is exactly `// ...` stands for unchanged code.
3. **Tests per topic.** Each topic's tests live in their own `_test.go` file named in the step, so a reader who copies tests only up to the current topic never hits a later topic's test.
4. **Run and output.** Each step ends with one command and its real output: `<pre class="output" data-test="shop/part-NN/pkg" data-test-run="TestA|TestB">` or `data-run="shop/part-NN/cmd/dukaan"`. Output that needs Postgres/Redis uses `data-output="illustrative"`, copied from a real `./check.sh --db` run, and the prose says so.
5. **Section shape** (`<section id="build">`, after Gotchas, before Interview): `<h2>Build the shop</h2>`; 1–2 sentences on what you add and why the shop needs it; the figures; the command and output; then `<p class="build-stuck">Stuck? Compare with <code>code/shop/part-NN</code>.</p>`.
6. **Memory aids**: 2–4 per topic, inside Concept (Gotchas allowed), next to the idea:
   `<aside class="hook"><p>everyday comparison, 1–2 sentences</p><p><b>Remember:</b> one line</p></aside>`.
7. **Replay** (last step of every Part task): copy the previous checkpoint to `$SP/replay/part-NN` (an empty module for Part 0), apply the Part's steps in topic order **exactly as the pages show them**, and run each step's command after applying it. Every failure is a bug in the page or the checkpoint: fix it, then replay again from the start. Ledger: `Task N: replay part-NN OK (topics a–b)`.
8. **Gate after every Part task**: `./check.sh --browser` exit 0. From Part 7 on, `./check.sh --db` as well.

## Review Focus

1. A reader copying a Part's steps in order gets code that compiles at every step (only the end-of-Part state is machine-checked): covered by the replay step, Rule 7.
2. The same `Idempotency-Key` sent twice **at the same time**: exactly one order and one charge. Test `TestIdempotentConcurrentSameKey` in Task 11.
3. Payment fails or times out after stock was reserved: the order is cancelled and the stock comes back, in memory **and** in Postgres. Tests `TestCheckoutPaymentTimeoutRestoresStock` (Task 7) and `storetest` case `CancelRestoresStock` (Task 9, run on Postgres in Task 10).
4. A cached product after a purchase or an admin price change: the product page never shows the old price after an admin update, and checkout never trusts cached stock. Test `TestCacheInvalidatedOnAdminUpdate` and `TestCheckoutReadsStoreNotCache` in Task 11.
5. A logged-out or expired session is refused: test `TestSessionExpiredAndLoggedOut` in Task 10.

---

## The shop's interfaces (introduced where named; later tasks use these exact names)

| Introduced | Package / name | Signature or shape |
|---|---|---|
| T1 (Part 0) | `cmd/dukaan` | `const version = "0.1.0"`; prints `dukaan 0.1.0` |
| T13 (Part 2) | `money` | `type Paise int64`; `func (p Paise) String() string` (`₹12.50`, `-₹12.50`, `₹0.05`); `func (p Paise) AddGST(ratePct int64) Paise`; `func (p Paise) PercentOff(pct int64) Paise`; `func Parse(s string) (Paise, error)` (`"12.50"`→1250, `"12"`→1200; errors on `"12.505"`, `"abc"`, `""`) |
| T13 | `catalog` | `type Product struct{ SKU, Name, Category string; Price money.Paise; Stock int }`; `func (p Product) Has(n int) bool`; `var ErrNotFound = errors.New("catalog: product not found")` |
| T14 | `order` | `type Line struct{ SKU string; Qty int; Price money.Paise }`; `type Status string` with `Pending`, `Paid`, `Cancelled`; `type Order struct{ ID, CustomerID string; Lines []Line; Total money.Paise; Status Status }` (T15 embeds `Timestamps`); `func (o Order) Sum() money.Paise` |
| T14 | `checkout` | `type Store interface { GetProduct(ctx, sku string) (catalog.Product, error); ListProducts(ctx context.Context) ([]catalog.Product, error); PlaceOrder(ctx, o order.Order) error /* reserves stock atomically, returns *OutOfStockError (T19) */; GetOrder(ctx, id string) (order.Order, error); SetStatus(ctx, id string, s order.Status) error /* Cancelled restores stock */ }`; `type Payments interface { Charge(ctx context.Context, key string, amount money.Paise) (paymentID string, err error) }` |
| T14 | `memstore`, `payment` | `memstore.New(products ...catalog.Product) *Store` implements `checkout.Store`; `payment.Fake{Delay time.Duration; Fail error}` implements `checkout.Payments` |
| T15 | `order` | `type Timestamps struct{ CreatedAt, UpdatedAt time.Time }`; `func (t *Timestamps) Touch(now time.Time)` |
| T16 | `page` | `type Page[T any] struct{ Items []T; Offset, Limit, Total int }`; `func Of[T any](all []T, offset, limit int) Page[T]` (limit ≤0 → 20, >100 → 100, offset<0 → 0); `func Filter[T any](xs []T, keep func(T) bool) []T` |
| T17 | `cart`, `receipt`, `internal/sku` | `cart.New() *Cart`; `(*Cart).Add(sku string, qty int) error`; `(*Cart).Remove(sku string)`; `(*Cart).Lines() []order.Line` (sorted by SKU, Price zero); `receipt.Render(o order.Order, names map[string]string) string`; `sku.Normalize(s string) (string, error)` |
| T18 | `memstore`, `catalog` | `(*Store).All() iter.Seq[catalog.Product]`; `catalog.InCategory(seq iter.Seq[Product], cat string) iter.Seq[Product]` |
| T19 | `checkout` | `var ErrOutOfStock, ErrEmptyCart, ErrPayment`; `type OutOfStockError struct{ SKU string; Want, Have int }` (`Is(ErrOutOfStock)` true); `type Service struct{ Store Store; Payments Payments; Now func() time.Time; NewID func() string }`; `func (s *Service) Checkout(ctx context.Context, customerID string, lines []order.Line, key string) (order.Order, error)` |
| T21 | `receipt` | `type Mailer interface{ Send(ctx context.Context, to, subject, body string) error }`; `fakemail.Mailer` (records sends, safe for concurrent use) |
| T22–23 | `receipt` | `NewPool(m Mailer, workers, queue int) *Pool`; `(*Pool).Submit(j Job) error` (`ErrBusy` when full); `(*Pool).Close(ctx) error`; `type Job struct{ To string; Order order.Order }` |
| T25 | `checkout` | `Service.PaymentTimeout time.Duration` (default 3s when zero) |
| T31 | `internal/storetest` | `func Run(t *testing.T, newStore func(t *testing.T, seed ...catalog.Product) checkout.Store)` |
| T34–35 | `httpapi` | `func New(svc *checkout.Service, store checkout.Store, log *slog.Logger) http.Handler` (T54 changes it to options); problem JSON `{"type","title","status","detail"}` with `Content-Type: application/problem+json` |
| T37 | `checkout.Store` (changed) | `ListProducts(ctx context.Context, offset, limit int) (page.Page[catalog.Product], error)` replaces the T14 form; `pgstore.New(pool *pgxpool.Pool) *Store`; `pgstore.Migrate(ctx, pool) error` (embedded `migrations/*.sql`) |
| T38 | `auth` | `HashPassword(pw string) (string, error)` (bcrypt cost 12); `CheckPassword(hash, pw string) bool`; `type User struct{ ID, Email, PasswordHash string; Admin bool }`; `type Users interface{ CreateUser; UserByEmail; CreateSession(ctx, userID string, tokenHash []byte, expires time.Time) error; SessionUser(ctx, tokenHash []byte, now time.Time) (User, error); DeleteSession }` |
| T39 | `config` | `func Load(getenv func(string) string) (Config, error)`; vars `DUKAAN_ADDR` (":8080"), `DUKAAN_DATABASE_URL` (empty → memstore), `DUKAAN_REDIS_URL` (empty → no cache), `DUKAAN_LOG_LEVEL` ("info"), `DUKAAN_SHUTDOWN_TIMEOUT` ("20s"), `DUKAAN_METRICS_ADDR` (":9090", used from T47) |
| T40 | `cache` | `type Backend interface{ Get(ctx, key string) ([]byte, bool, error); Set(ctx, key string, v []byte, ttl time.Duration) error; Del(ctx, keys ...string) error }`; `cache.NewProducts(store checkout.Store, b Backend) *Products` (also a `checkout.Store`; TTL 5m ±10%, singleflight) |
| T54 | `httpapi` (changed) | `func New(svc *checkout.Service, store checkout.Store, opts ...Option) http.Handler`; `WithLogger`, `WithLoginLimit(perMinute int)`, `WithMetrics(*obs.Metrics)` |

HTTP API (final): `GET /healthz`, `GET /readyz`, `GET /v1/products?offset&limit`, `GET /v1/products/{sku}`, `POST /v1/signup`, `POST /v1/login`, `POST /v1/logout`, `POST /v1/orders` (needs session + `Idempotency-Key`), `GET /v1/orders`, `GET /v1/orders/{id}`, `POST /v1/admin/products`, `PATCH /v1/admin/products/{sku}`. Status mapping: `ErrNotFound`→404, `ErrOutOfStock`→409, bad input/`ErrEmptyCart`→400, idempotency key reused with a different body→422, `ErrPayment`→502, no session→401, not admin→403.

---

### Task 1: sitekit and check.sh support for the shop

**Files:**
- Modify: `tools/sitekit/check.go` (sections, hooks, build checks, `data-in`, `data-test-run`, shop checks)
- Modify: `tools/sitekit/embed.go` (pass `data-test-run`)
- Create: `tools/sitekit/shop_test.go`
- Modify: `check.sh` (shop step, `--db` flag, `export GOPROXY=off`)
- Create: `code/shop/replaced.txt` (header comment only)

**Interfaces:**
- Produces: `RequiredSections = concept, animation, use-case, code, gotchas, build, interview, recap`; `func checkpointFor(kicker string) (string, bool)`; problem messages below (tests grep them).

**Behaviour:**
- `build` and hooks are required for a topic **if that topic, or any topic after it in guide order (from `nav-data.js`), already has `section#build`**. A topic with no build section after the last built one is fine. This lets Parts land one at a time while catching skipped topics.
- `checkpointFor`: `"Part 0, topic 1"`→`part-00`, `"Part 1B, topic 56"`→`part-01b`, `"Part 7, topic 34"`→`part-07`, `"Part 10, topic 53"`→`part-10`; anything else → false.
- Guide order of checkpoints: `part-00, part-01, part-01b, part-02 … part-10`.

- [ ] **Step 1: Write failing tests in `shop_test.go`** using the existing fixture helpers in `check_test.go` (`edit`, `wantProblem`):
  - `TestCheckpointFor`: the four mappings above, plus `"Topic 3"` → false.
  - `TestBuildRequiredBeforeLastBuilt`: fixture with two topics; add `section#build` to the second only → `wantProblem(..., "missing section build")` on the first; remove it → no such problem.
  - `TestBuildSectionOrder`: build placed after interview → problem containing `section order is`.
  - `TestHooksRequired`: built topic with one `aside.hook` → `has 1 memory hooks, need at least 2`; a hook without `<b>Remember:</b>` → `memory hook without a Remember line`.
  - `TestBuildNamesCheckpoint`: build section without `code/shop/part-` text → `build section names no checkpoint`; naming `part-07` when kicker is Part 1 → `build section names code/shop/part-07, want code/shop/part-01`; missing directory → `checkpoint code/shop/part-01 not found`.
  - `TestDataInSubsequence`: file `a\nb\nc\nd`; snippet `a\n// ...\nc` → ok; snippet `c\na` → `data-in shop/... : line "a" not found in order`.
  - `TestDataTestRun`: `programOutput` with `data-test-run="TestX"` passes `-run ^(TestX)$` (assert via a fixture package with `TestX` and `TestY`; output contains `TestX`, not `TestY`).
  - `TestTestsCarryForward`: `part-01/a_test.go` exists, `part-01b` lacks it → `part-01b: test file a_test.go from part-01 missing (list it in code/shop/replaced.txt if replaced on purpose)`; adding line `part-01b a_test.go` to `replaced.txt` clears it.
  - `TestCheckpointModulePath`: wrong `module` line → `go.mod module must be github.com/you/dukaan`.

- [ ] **Step 2: Run** `cd tools && go test ./sitekit -run 'Checkpoint|Build|Hooks|DataIn|DataTestRun|CarryForward' ` — Expected: FAIL (undefined `checkpointFor`, missing problems).

- [ ] **Step 3: Implement** in `check.go`: the rules above; `data-in` compares trimmed non-blank lines, skipping `// ...` lines; shop checks run only when `code/shop` exists; `embed.go` leaves `data-in` figures untouched (they have no `data-src`) and passes `data-test-run` through `programOutput`.

- [ ] **Step 4: Run** the same command — Expected: PASS. Then `cd tools && go test ./...` — Expected: `ok`.

- [ ] **Step 5: check.sh.** Add `export GOPROXY=off` near the top. Add a step `== shop checkpoints` after "ext module": for each `code/shop/part-*/` with a `go.mod`: `gofmt -l` empty, `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...` with `GOFLAGS=-mod=readonly`; print `shop: N checkpoints OK` (or `shop: no checkpoints yet`). Add `--db`: before the shop step, `docker run -d --rm --name guide-shop-pg -e POSTGRES_PASSWORD=guide -p 127.0.0.1:55432:5432 postgres:17-alpine` and `docker run -d --rm --name guide-shop-redis -p 127.0.0.1:56379:6379 redis:7-alpine`, wait for `docker exec guide-shop-pg pg_isready -U postgres` (≤30 s), export `DUKAAN_TEST_POSTGRES=postgres://postgres:guide@127.0.0.1:55432/postgres?sslmode=disable` and `DUKAAN_TEST_REDIS=redis://127.0.0.1:56379/0`, and `trap 'docker stop guide-shop-pg guide-shop-redis >/dev/null 2>&1' EXIT`. Before starting, check that ports 55432 and 56379 are free and that no container with those names exists. If either is taken, stop with a message instead of touching it.

- [ ] **Step 6: Verify** `./check.sh --browser` — Expected: exit 0, `shop: no checkpoints yet`, `site OK`. `./check.sh --db` — Expected: exit 0, and afterwards `docker ps -a --filter name=guide-shop` lists nothing.

---

### Task 2: Part 0 (Topic 1): hook and build styles, first checkpoint

**Files:** Modify `assets/css/guide.css`, `topics/01-setup.html`. Create `code/shop/part-00/go.mod`, `cmd/dukaan/main.go`, `cmd/dukaan/version.go`, `cmd/dukaan/version_test.go`.

- [ ] **Step 1: Failing test** `TestVersion`: `version == "0.1.0"` and `banner() == "dukaan 0.1.0"`. Run `cd code/shop/part-00 && go test ./...` — Expected: FAIL (undefined).
- [ ] **Step 2: Implement** `version.go` (`const version`, `func banner() string`) and `main.go` (prints `banner()`). Run again — Expected: PASS; `go run ./cmd/dukaan` prints `dukaan 0.1.0`.
- [ ] **Step 3: CSS.** `.hook`: an in-column box (not floated, unlike `.js-note`), built from existing color tokens; the `Remember:` line sits on its own line in the heading font. `#build`: style the step's numbered file list and `.build-stuck`. Both must work in print and with reduced motion, and be readable in light and dark if the site has both.
- [ ] **Step 4: Page.** In Topic 1, add 2 hooks (module = the shop's address label; `go run` vs `go build`: tasting while cooking vs packing a tiffin) and a build section: create the folder, run `go mod init github.com/you/dukaan` (swap in your own GitHub name), add the two files and the test, then `go run ./cmd/dukaan` (`data-run="shop/part-00/cmd/dukaan"`). End with one line: "By Topic 55 this folder is a full shop backend."
- [ ] **Step 5: Replay** (Rule 7), then **gate** `./check.sh --browser` — Expected: exit 0, `shop: 1 checkpoints OK`.

---

### Task 3: Part 1 (Topics 2–12): price math and the first cart (`part-01`, all in `cmd/dukaan`, package main)

Start `part-01` as a copy of `part-00`. Each row is one topic: what to add, files, the test with its key assertions. Struct types without methods are allowed from Topic 9 on, with a one-line pointer to Topic 13.

| Topic | Adds | Files (+ test file) | Test and key assertions |
|---|---|---|---|
| 2 | a welcome banner made from a few functions; `main` calls it | `cmd/dukaan/welcome.go` (+`welcome_test.go`) | `TestWelcome`: contains `dukaan 0.1.0` and `open for orders` |
| 3 | shop constants: name, currency `INR`, GST 18 | `shopinfo.go` (+`shopinfo_test.go`) | `TestShopConstants`: `gstPercent == 18`, `currency == "INR"` |
| 4 | prices as whole paise; format them | `price.go` (+`price_test.go`) | `TestFormatINR`: 0→`₹0.00`, 1250→`₹12.50`, 5→`₹0.05`, -1250→`-₹12.50`, 123456789→`₹1234567.89` |
| 5 | GST and percent off, rounding half up | `tax.go` (+`tax_test.go`) | `TestAddGST`: (10000,18)→11800, (999,18)→1179, (1,18)→1; `TestPercentOff`: (999,10)→899, (1000,100)→0 |
| 6 | coupon rules with `switch` | `coupon.go` (+`coupon_test.go`) | `TestCoupon`: `WELCOME10` on 50000→5000 off; `FLAT50` on 49999→0,false, on 50000→5000; unknown→0,false |
| 7 | a line total that can fail | `line.go` (+`line_test.go`) | `TestLineTotal`: (1250,3)→3750,nil; qty 0 or -1 → error; qty 1000 → error "qty over 999" |
| 8 | timing helper used with `defer` | `timing.go` (+`timing_test.go`) | `TestTimed`: fake logger gets one line starting `checkout took` |
| 9 | cart lines in a slice; adding the same SKU merges | `lines.go` (+`lines_test.go`) | `TestAddLine`: TEA×2 + TEA×1 → one line ×3; `TestRemoveLine` keeps order of the rest |
| 10 | stock levels in a map; what's missing | `stock.go` (+`stock_test.go`) | `TestMissing`: returns sorted SKUs with too little stock; SKU absent from the map counts as 0 |
| 11 | clean up SKUs | `sku.go` (+`sku_test.go`) | `TestNormalizeSKU`: `" tea-01 "`→`TEA-01`; `"té-1"`, `"ab"`, 33 chars, `"A B"` → error |
| 12 | take stock through a pointer | `take.go` (+`take_test.go`) | `TestTakeStock`: stock 5 take 3 → true, 2 left; take 3 again → false, still 2 |

- [ ] **Step 1:** For each row in order: write the test, run `go test ./cmd/dukaan -run <Test>` (Expected: FAIL), implement, run again (Expected: PASS).
- [ ] **Step 2:** Topic pages 2–12: 2–4 hooks each, and a build section per Rule 5 (files that only one topic touches are whole-file figures; `main.go` changes are `data-in` snippets).
- [ ] **Step 3:** Replay, then gate.

---

### Task 4: Part 1B (Topics 56–60): receipts, time, categories, CSV (`part-01b`)

| Topic | Adds | Files (+test) | Test |
|---|---|---|---|
| 56 | a printed receipt with aligned columns | `receipt.go` | `TestFormatReceipt`: exact golden string for 2 lines + GST + total |
| 57 | order time in IST; delivery date that skips Sundays | `ordertime.go` | `TestOrderStamp`: 2026-03-07 10:00 UTC → `2026-03-07 15:30 IST`; `TestDeliveryBy`: Sat + 1 day → Mon |
| 58 | category tree to paths (recursion) | `category.go` | `TestCategoryPaths`: `Food/Tea`, `Food/Tea/Green`, depth 4 |
| 59 | read a catalog CSV; search | `catalogcsv.go` | `TestParseCatalog`: header `sku,name,category,price,stock`, price as `"12.50"`; bad row → error naming the line number; `TestSearch`: case-insensitive, all words must match |
| 60 | sort products; `main` now prints the catalog | `sortprod.go`, `catalog.csv`, `main.go` replaced (Part 0 file) | `TestSortProducts`: by price then name; by name; `go run` output shown (`data-run`) |

- [ ] **Step 1:** TDD each row as in Task 3. **Step 2:** pages 56–60: hooks + build sections. **Step 3:** replay, gate.

---

### Task 5: Part 2 (Topics 13–18): packages, interfaces, generics (`part-02`)

| Topic | Adds | Files | Tests |
|---|---|---|---|
| 13 | `money` and `catalog` packages with methods (move `price.go`, `tax.go` logic) | `money/money.go`, `catalog/product.go` | `money/money_test.go`: `TestString` (Task 3 values), `TestAddGST`, `TestPercentOff`, `TestParse`; `catalog/product_test.go`: `TestHas` |
| 14 | `order` package; `checkout.Store`/`Payments` interfaces; `memstore`; `payment.Fake` | `order/order.go`, `checkout/ports.go`, `memstore/memstore.go`, `payment/fake.go` | `memstore/memstore_test.go`: `TestPlaceOrderReservesStock`, `TestCancelRestoresStock`, `var _ checkout.Store = (*Store)(nil)` |
| 15 | `Timestamps` embedded in `Order` | `order/timestamps.go` (+snippet in `order.go`) | `order/timestamps_test.go`: `TestTouch` (CreatedAt set once, UpdatedAt each call; `o.CreatedAt` works through embedding) |
| 16 | `page.Page[T]`, `Filter` | `page/page.go` | `TestOf`: 45 items, offset 40 limit 20 → 5 items, Total 45; limit 0 → 20; 500 → 100; offset beyond → empty, Total kept |
| 17 | everything else moves into packages; `internal/sku`; `main` uses packages | `cart/cart.go`, `receipt/receipt.go`, `catalog/csv.go`, `catalog/search.go`, `catalog/category.go`, `order/time.go`, `internal/sku/sku.go`, `cmd/dukaan/main.go` | tests move with their code; every moved `_test.go` from `part-01b` is listed in `replaced.txt` as `part-02 <old path>` |
| 18 | iterators over products | `memstore` snippet (`All`), `catalog/iter.go` | `catalog/iter_test.go`: `TestInCategory` stops early on `break` (yield returns false is respected) |

Topic 17's step explains module layout, `internal/`, and why the move happens now (Rule 1).

- [ ] **Step 1:** TDD each row. **Step 2:** pages 13–18: hooks + build. **Step 3:** replay, gate.

---

### Task 6: Part 3 (Topics 19–20): errors and the checkout service (`part-03`)

| Topic | Adds | Files | Tests |
|---|---|---|---|
| 19 | domain errors; `checkout.Service.Checkout` (validate lines, price from store, reserve, charge, mark paid) | `checkout/errors.go`, `checkout/service.go`; memstore returns `fmt.Errorf("get %s: %w", sku, catalog.ErrNotFound)` and `*OutOfStockError` (snippet; Part 2 file) | `checkout/service_test.go`: `TestCheckoutHappyPath` (status Paid; Total = Σ price×qty, because catalog prices already include GST), `TestCheckoutEmpty` (`errors.Is(err, ErrEmptyCart)`), `TestCheckoutOutOfStock` (`errors.As` gives SKU, Want, Have), `TestCheckoutUnknownSKU` (`errors.Is(err, catalog.ErrNotFound)`), `TestCheckoutPaymentFails` (`ErrPayment`, order Cancelled, stock restored) |
| 20 | panic guard for goroutines and handlers | `internal/safe/safe.go`: `Go(log *slog.Logger, fn func())`, `Do(fn func() error) error` | `safe_test.go`: `TestDoTurnsPanicIntoError` (message contains the panic value), `TestGoLogsPanic` |

Ruling for the executor: prices are GST-inclusive in the catalog (as Indian retail MRP is); `receipt.Render` shows the GST part (`price × 18/118`, rounded) for information. Record it as a ruling.

- [ ] Steps: TDD each row; pages 19–20; replay; gate.

---

### Task 7: Part 4 (Topics 21–27): concurrency (`part-04`)

| Topic | Adds | Files | Tests |
|---|---|---|---|
| 21 | `Mailer`, `fakemail`, send receipts concurrently with a WaitGroup | `receipt/mailer.go`, `receipt/fakemail/fakemail.go`, `receipt/sendall.go` | `TestSendAll` (10 orders → 10 sends, order irrelevant) |
| 22 | receipt worker pool on a channel | `receipt/pool.go` | `TestPoolSendsEveryJob` |
| 23 | `select`: `Submit` returns `ErrBusy` when the queue is full; per-send timeout | snippet in `pool.go` | `TestSubmitBusy`, `TestSendTimeout` |
| 24 | memstore guarded by `sync.Mutex` (Part 2 file: change shown and explained) | snippet in `memstore.go` | `TestPlaceOrderConcurrentNeverOversells`: stock 10, 100 goroutines each buy 1 → exactly 10 succeed, 90 `ErrOutOfStock`, stock 0 |
| 25 | payment call with `context.WithTimeout` (`PaymentTimeout`, default 3s) | snippet in `service.go` | `TestCheckoutPaymentTimeoutRestoresStock`: Fake Delay 50ms, timeout 10ms → `ErrPayment` wrapping `context.DeadlineExceeded`, order Cancelled, stock restored |
| 26 | price lines with bounded fan-out (4 at a time) | `checkout/quote.go` | `TestQuoteBounded` (store fake counts max concurrent calls ≤ 4; first error cancels the rest) |
| 27 | pool shuts down without leaking goroutines | snippet in `pool.go` (`Close` drains then stops) | `TestPoolCloseNoLeak` (goroutine count back to baseline within 1s) |

All tests pass under `-race` (check.sh runs it).

- [ ] Steps: TDD each row; pages 21–27; replay; gate.

---

### Task 8: Part 5 (Topics 28–30): memory and the runtime (`part-05`)

| Topic | Adds | Files | Tests |
|---|---|---|---|
| 28 | receipt rendering with a pre-sized `strings.Builder` | `receipt/receipt.go` replaced (Part 2 file) | `BenchmarkRender`; `TestRenderAllocs`: `testing.AllocsPerRun` ≤ the value you measure after the fix (state both numbers in the step as illustrative output) |
| 29 | memory limit from `DUKAAN_MEMORY_LIMIT` (`"256MiB"`) via `debug.SetMemoryLimit` | `internal/memlimit/memlimit.go`: `Parse(s string) (int64, error)` | `TestParse`: `256MiB`→268435456, `1GiB`, `""`→-1 (unset), `12XB`→error |
| 30 | startup line with GOMAXPROCS and NumCPU | `internal/runtimeinfo/runtimeinfo.go`: `Describe() string` | `TestDescribe` contains `gomaxprocs=` |

Topic 30's step text says honestly that the code is small, and that the point is knowing the runtime picks GOMAXPROCS from the container's CPU limit (verify the version against `api/go1.*.txt` before stating it, per memory).

- [ ] Steps: TDD; pages 28–30; replay; gate.

---

### Task 9: Part 6 (Topics 31–33): testing and tooling (`part-06`)

| Topic | Adds | Files | Tests |
|---|---|---|---|
| 31 | a shared Store test suite; memstore runs it | `internal/storetest/storetest.go`, `memstore/contract_test.go` | cases: `GetMissing` (ErrNotFound), `PlaceAndGet`, `OutOfStockLeavesStockAlone`, `CancelRestoresStock`, `CancelTwiceRestoresOnce`, `ConcurrentNeverOversells` |
| 32 | checkout benchmark; fuzz test for the CSV reader | `checkout/bench_test.go`, `catalog/fuzz_test.go` | `BenchmarkCheckout`; `FuzzParseCSV` (never panics; a parsed product's price ≥ 0 and SKU normalized); seed corpus in `testdata/fuzz` |
| 33 | `Makefile` (`fmt`, `vet`, `test`, `race`, `check`) | `Makefile` | verify: `make check` exit 0 (no Go test; the step shows its output as illustrative) |

- [ ] Steps: TDD; pages 31–33; replay; gate.

---

### Task 10: Part 7a (Topics 34–39): HTTP API, Postgres, login, config (`part-07`)

`part-07/go.mod` adds pgx, x/crypto, x/time, x/sync, go-redis (versions in Tech Stack); `go.sum` must resolve offline (`GOPROXY=off go mod tidy`).

| Topic | Adds | Files | Tests |
|---|---|---|---|
| 34 | `httpapi.New`, `/healthz`, `GET /v1/products/{sku}`; `main` runs an `http.Server` with timeouts (read header 5s, read 10s, write 15s, idle 60s) | `httpapi/server.go`, `httpapi/products.go`, `cmd/dukaan/main.go` replaced | `httpapi/products_test.go`: `TestGetProduct` (200 JSON with price as paise int and `"price_display":"₹12.50"`), `TestGetProductMissing` (404 problem JSON) |
| 35 | list with offset/limit; `POST /v1/orders`, `GET /v1/orders/{id}`; strict JSON (unknown fields → 400, body > 1 MiB → 413) | `httpapi/orders.go`, `httpapi/problem.go`, snippet in `products.go` | `httpapi/orders_test.go`: `TestCreateOrder` (201 + `Location`), `TestCreateOrderOutOfStock` (409), `TestCreateOrderUnknownField` (400), `TestCreateOrderTooBig` (413), `TestListPaging` |
| 36 | middleware: request ID (`X-Request-ID`), slog access log, recover → 500 | `httpapi/middleware.go` | `httpapi/middleware_test.go`: `TestRequestIDEchoed`, `TestRecoverReturns500`, `TestAccessLogHasStatus` |
| 37 | Postgres store (pgx pool), embedded migrations, checkout transaction locking product rows `FOR UPDATE` in SKU order; `ListProducts` becomes paged (interface change) | `pgstore/pgstore.go`, `pgstore/migrate.go`, `migrations/001_init.sql`, `pgstore/contract_test.go`, memstore snippet | `pgstore/contract_test.go` runs `storetest.Run` on a fresh schema per test; skips unless `DUKAAN_TEST_POSTGRES` is set |
| 38 | signup/login/logout; bcrypt; session token (32 random bytes, only its SHA-256 stored, 7-day expiry); cookie `dukaan_session` (`HttpOnly; Secure; SameSite=Lax`); `requireUser`, `requireAdmin`; admin product endpoints; orders belong to the user | `auth/password.go`, `auth/session.go`, `httpapi/auth.go`, `httpapi/admin.go`, `migrations/002_users.sql`, memstore + pgstore snippets | `auth/password_test.go`; `httpapi/auth_test.go`: `TestOrdersNeedLogin` (401), `TestAdminNeedsAdmin` (403), `TestSessionExpiredAndLoggedOut` (both → 401), `TestLoginWrongPasswordSameError` |
| 39 | `config.Load`; JSON slog; graceful shutdown (SIGTERM → `/readyz` 503 → `Shutdown` with timeout → close pool) | `config/config.go`, `httpapi/health.go`, `cmd/dukaan/main.go` snippet | `config/config_test.go`: defaults, bad duration → error, bad log level → error; `httpapi/health_test.go`: `TestReadyzFailsWhenDraining` |

- [ ] Steps: TDD each row; pages 34–39; replay; gate **and** `./check.sh --db` (Postgres contract tests run and pass, then containers are gone).

---

### Task 11: Part 7b (Topics 40–45): cache, queue, reliability, security, wiring (still `part-07`)

| Topic | Adds | Files | Tests |
|---|---|---|---|
| 40 | Redis cache-aside for product reads; invalidate on admin update; checkout always reads the store | `cache/products.go`, `cache/redis.go` (go-redis `Backend`), `cache/memory.go` (test `Backend`) | `TestCacheHitSkipsStore`, `TestCacheSingleflight` (50 concurrent misses → 1 store call), `TestCacheInvalidatedOnAdminUpdate`, `TestCheckoutReadsStoreNotCache`; `TestRedisBackend` skips unless `DUKAAN_TEST_REDIS` |
| 41 | no code: `docs/grpc.md`, where gRPC would fit (shop ↔ a separate inventory service) and what would change | `docs/grpc.md` | none; build section says why and shows the note |
| 42 | outbox: a paid order writes an `order.paid` row in the same transaction; a worker sends receipts and marks rows sent (`FOR UPDATE SKIP LOCKED`); memstore has the same behaviour | `migrations/003_outbox.sql`, `receipt/outbox.go`, store snippets | `TestOutboxSendsOnce` (worker crash before marking → redelivery → mailer dedupes by order ID → one email), Postgres version in the contract suite |
| 43 | `Idempotency-Key` required on `POST /v1/orders`; retries with backoff and jitter (3 tries, only retryable errors); circuit breaker on payments (5 failures → open 30s → one probe) | `checkout/idempotency.go`, `payment/retry.go`, `payment/breaker.go`, `migrations/004_idempotency.sql` | `TestIdempotentSameKeySameOrder`, `TestIdempotentDifferentBody422`, `TestIdempotentConcurrentSameKey` (two at once → one order, one charge), `TestRetryStopsOnNonRetryable`, `TestBreakerOpensAndProbes` (fake clock) |
| 44 | security headers; login rate limit 5/min per IP (`x/time/rate`); password ≥ 10 chars; tokens and passwords never logged | `httpapi/security.go` | `TestSecurityHeaders`, `TestLoginRateLimited` (6th → 429 with `Retry-After`), `TestLogsRedactSecrets` |
| 45 | final wiring in `main` (config → store → cache → service → outbox worker → server → shutdown in reverse); end-to-end test on memstore | `cmd/dukaan/main.go` replaced, `cmd/dukaan/e2e_test.go` | `TestEndToEnd`: signup → promote admin (test helper) → add product → login as customer → order → receipt sent → order listed; output shown with `data-test-run="TestEndToEnd"` |

Topic 45's step opens with one line: "The link shortener above taught the shape; here the same shape runs the shop."

- [ ] Steps: TDD each row; pages 40–45; replay; gate and `--db`.

---

### Task 12: Part 8 (Topics 46–49): ship it (`part-08`)

| Topic | Adds | Files | Check |
|---|---|---|---|
| 46 | multi-stage `Dockerfile` (`golang:1.27-alpine` build with `CGO_ENABLED=0 -trimpath -ldflags "-s -w -X main.version=…"`, `gcr.io/distroless/static-debian12:nonroot` runtime, `EXPOSE 8080 9090`), `.dockerignore`, `compose.yaml` (app + postgres + redis, healthchecks) | those files | not built (Global Constraints); the step says so; reviewed against Topic 46's rules; the `-X` flag works with `var version` (change `const` to `var`; test still passes) |
| 47 | Prometheus metrics on `DUKAAN_METRICS_ADDR`: `dukaan_http_requests_total{route,method,code}`, `dukaan_http_request_duration_seconds{route}`, `dukaan_orders_total{status}`, `dukaan_outbox_pending` | `obs/metrics.go`, httpapi snippet | `TestMetricsCountRequests` (`prometheus/testutil`), route label is the pattern (`/v1/products/{sku}`), never the raw path |
| 48 | `.github/workflows/ci.yml`: gofmt, vet, `go test -race ./...` with postgres and redis service containers and the `DUKAAN_TEST_*` env vars; Docker build on `main` | that file | not run; reviewed line by line against Topic 48 |
| 49 | profile `GET /v1/products`, fix the biggest cost the profile shows, benchmark before/after | depends on the profile; `httpapi/bench_test.go` | `BenchmarkListProducts`; before/after numbers in the step as illustrative output from a real run |

- [ ] Steps: TDD where there are tests; pages 46–49; replay; gate and `--db`.

---

### Task 13: Part 9 (Topics 50–52): admin CLI, files, Kubernetes (`part-09`)

| Topic | Adds | Files | Tests |
|---|---|---|---|
| 50 | `dukaanctl` (Cobra): `products import FILE`, `products export [FILE]`, `users promote EMAIL`, `migrate` | `cmd/dukaanctl/*.go` (`newRootCmd(deps) *cobra.Command`) | `TestPromote`, `TestUnknownCommandExit2`, usage on stderr |
| 51 | CSV import streams with `bufio` (max 10 MiB, errors name the line); export writes to a temp file and renames | `catalog/csvio.go` | `TestExportAtomic` (failed write leaves the old file), `TestImportTooBig`, `TestImportReportsLine` |
| 52 | `deploy/k8s/`: `deployment.yaml` (3 replicas, liveness `/healthz`, readiness `/readyz`, requests/limits, non-root, `terminationGracePeriodSeconds: 30` > 20s shutdown), `service.yaml`, `configmap.yaml`, `secret.example.yaml`, `hpa.yaml`; `/readyz` pings the database | those files, health snippet | `TestReadyzChecksDatabase` (fake pinger failing → 503) |

- [ ] Steps: TDD; pages 50–52; replay; gate and `--db`.

---

### Task 14: Part 10 (Topics 53–55) and the portfolio (`part-10`)

| Topic | Adds | Files | Tests |
|---|---|---|---|
| 53 | how the shop would scale: numbers, first bottleneck, next steps (read replicas, cache, splitting orders, queue) | `docs/scaling.md` | none |
| 54 | functional options for `httpapi.New` (interface table T54) | `httpapi/options.go`, `server.go` replaced | `TestOptionsDefaults`, `TestWithLoginLimit` |
| 55 | gotchas checklist, each item pointing at the shop file that handles it; regression test for the typed-nil error | `docs/gotchas.md`, `checkout/gotchas_test.go` | `TestNoTypedNilError` |
| — | portfolio: `README.md` (what it is, features, how to run with `compose.yaml` and without, API summary, tests, design decisions, what's next), `docs/architecture.svg` (in the site's figure style), `docs/api.md` (every endpoint: request, response, errors), `docs/what-i-built.md` (problem, choices and trade-offs, what was hard, numbers from your own runs) | those files | `README` commands are run once in replay and work |

- [ ] Steps: TDD; pages 53–55; portfolio files; replay; gate and `--db`.

---

### Task 15: project page, home, final checks

**Files:** Create `project.html`. Modify `index.html`, the shared navigation (wherever `practice.html` is linked), and `tools/browser/check.js` if its page list is not a glob.

- [ ] **Step 1: Failing test** in `shop_test.go`: `TestProjectPage`: `project.html` exists; it links every checkpoint; it has 10–15 `details.qa[data-level]`, covering all three levels. Run it — Expected: FAIL.
- [ ] **Step 2: `project.html`**: what `dukaan` is, the architecture diagram (inline SVG, same as `docs/architecture.svg`), a topic → feature table (all 60 topics, linked), how to run the final version, and "Explain your project in an interview" with 10–15 Q&As in the site's Q&A markup (each answer opens with `<b>Short answer:</b>`). Run the test — Expected: PASS.
- [ ] **Step 3: Home**: a short "The shop you build" section linking to `project.html`; header navigation gets a link to `project.html` next to Practice.
- [ ] **Step 4: Verify**: `./check.sh --browser` exit 0 (65 pages); `./check.sh --db` exit 0; interview data still `651 questions`; every one of the 60 topics has `section#build` and ≥2 hooks (`grep -L 'id="build"' topics/*.html` prints nothing); no private paths (`grep -rlE '/Volumes/|/Users/' *.html topics code/shop` prints nothing); `docker ps -a --filter name=guide-shop` is empty.
- [ ] **Step 5: Final self-review** (no subagent tool): read the spec, then the topic → feature table, then each checkpoint's diff against the one before it, looking at the Review Focus items. Ledger `Final review: self-review (no subagent tool)`. Update memory `go-guide-status.md` (shop checkpoints, `--db`, Docker approval scope, the Rules for steps).
