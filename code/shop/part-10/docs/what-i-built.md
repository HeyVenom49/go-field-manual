# What I built, and why

*A write-up to adapt for your portfolio. The numbers are from the guide
author's runs; replace them with your own (each section says how to get
them).*

## The problem

A small online shop needs a backend that never sells stock it doesn't
have, never charges a customer twice, and keeps working when a payment
provider, an email server or a cache misbehaves. I wanted to build one
the way a production team would: tested, observable, and deployable.

## What it does

Customers browse products, sign up, log in, and place orders. An order
reserves stock and charges a payment provider in one flow; if the
payment fails, the stock goes back. Paid orders get a receipt by email.
Admins add and change products over the API, and the owner has a
command-line tool for migrations, promoting admins, and CSV
import/export. See `docs/api.md`.

## Choices and trade-offs

- **A modular monolith, not microservices.** One program with clear
  packages (`checkout`, `catalog`, `order`, `money`, `auth`) and adapters at
  the edge (`httpapi`, `memstore`, `pgstore`, `cache`). One deploy, no
  network between parts. `docs/grpc.md` shows where I'd split first, and why
  not yet.
- **Two stores, one contract.** A memory store for tests and demos, Postgres
  for production. Both pass the same test suite (`internal/storetest`), so
  they can't drift apart.
- **Correctness in the database.** Stock is checked with `SELECT … FOR UPDATE`
  in SKU order (no deadlocks) and a `CHECK (stock >= 0)` as the last line
  of defense. A test fires 100 concurrent orders at 10 units: exactly 10 win.
- **Idempotency keys** on orders, so a retried request can't order twice; a
  concurrency test sends ten at once with one key.
- **A transactional outbox** for receipts: marking an order paid writes the
  outbox row in the same transaction, and a worker sends emails later.
- **Retries with jitter behind a circuit breaker** for payments; a declined
  card is never retried.
- **Cache only where it's safe**: product reads go through Redis; checkout
  always reads the database.
- **Server-side sessions**, not JWTs: logout really logs out, and the
  database holds only a hash of each token.

## What was hard

- Making the database tests honest: each test gets its own Postgres schema,
  and CI fails if they were skipped rather than run.
- Idempotency under concurrency: the first request with a key must "claim"
  it atomically, and a failed attempt must release it so a retry can work.
- Graceful shutdown in the right order: fail readiness, keep serving a few
  seconds, finish requests, stop the worker, then close the database.

## Numbers from my runs

| What | Result | How to get yours |
|---|---|---|
| A page of products (5,000 in the catalog) | 637 µs → 7 µs per request after one profile-guided fix | `go test -bench ListProducts -benchmem ./httpapi` |
| Overselling test | 100 concurrent orders, 10 in stock, 10 succeed | `go test -race -run Oversell ./...` |
| Fuzzing the CSV reader | ~1.6 million inputs in 20 s, no failures | `go test -fuzz FuzzParseCSV -fuzztime 20s ./catalog` |
| Tests | every package passes with `-race`; 30 database tests against real Postgres and Redis | `make check`, then with `DUKAAN_TEST_POSTGRES` and `DUKAAN_TEST_REDIS` set |

## What I'd do next

The first scaling steps are in `docs/scaling.md`: an explicit connection
pool size, a shared (Redis) login limiter, and read replicas when the
numbers call for them.
