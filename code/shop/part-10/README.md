# dukaan

An online shop backend in Go: products, accounts, orders with real stock
and payments, receipts by email, an admin API and an admin CLI. Built
step by step to production standards: tested with the race detector and
real databases, observable, and ready for Docker and Kubernetes.

![Architecture](docs/architecture.svg)

## Features

- **Catalog**: paged product listing, product pages cached in Redis.
- **Accounts**: sign-up, login with bcrypt and server-side sessions
  (HttpOnly cookies), logout, admin roles, a login rate limit.
- **Orders**: stock is reserved in one Postgres transaction and can't go
  below zero; `Idempotency-Key` makes retries safe; failed payments put
  the stock back.
- **Payments**: retries with backoff and jitter behind a circuit breaker
  (a fake provider stands in for a real one).
- **Receipts**: a transactional outbox and a background worker.
- **Operations**: JSON logs with request IDs, Prometheus metrics, health
  and readiness checks, graceful shutdown, config from environment
  variables.
- **Admin CLI** (`dukaanctl`): migrations, promoting admins, CSV
  import/export.

## Run it

With Docker, everything at once (Postgres, Redis and the shop):

```sh
docker compose up --build
curl localhost:8080/v1/products
```

Without Docker, the shop runs on its built-in memory store (everything is
lost on restart):

```sh
go run ./cmd/dukaan
curl localhost:8080/v1/products/TEA-01
```

Settings are environment variables: `DUKAAN_ADDR` (default `:8080`),
`DUKAAN_DATABASE_URL`, `DUKAAN_REDIS_URL`, `DUKAAN_LOG_LEVEL`,
`DUKAAN_METRICS_ADDR` (default `:9090`), `DUKAAN_SHUTDOWN_TIMEOUT`,
`DUKAAN_DRAIN_DELAY`, `DUKAAN_MEMORY_LIMIT`. See `config/config.go`.

## API

Summary below; every request, response and error is in
[docs/api.md](docs/api.md).

| | |
|---|---|
| `GET /v1/products`, `GET /v1/products/{sku}` | browse |
| `POST /v1/signup`, `/v1/login`, `/v1/logout` | accounts |
| `POST /v1/orders`, `GET /v1/orders`, `GET /v1/orders/{id}` | orders (logged in) |
| `POST /v1/admin/products`, `PATCH /v1/admin/products/{sku}` | admin |
| `GET /healthz`, `GET /readyz` | health |

## Tests

```sh
make check    # gofmt, go vet, go test -race ./...
```

The database tests skip unless you give them a Postgres and a Redis
(throwaway containers are fine):

```sh
export DUKAAN_TEST_POSTGRES='postgres://postgres:dev@127.0.0.1:5432/postgres?sslmode=disable'
export DUKAAN_TEST_REDIS='redis://127.0.0.1:6379/0'
go test -count=1 ./pgstore ./cache
```

Both stores (memory and Postgres) pass the same contract suite in
`internal/storetest`. CI (`.github/workflows/ci.yml`) runs everything,
with real Postgres and Redis, on every push.

## Design decisions

- A modular monolith: core packages (`checkout`, `catalog`, `order`,
  `money`, `auth`) know nothing about HTTP or SQL; adapters (`httpapi`,
  `memstore`, `pgstore`, `cache`) sit at the edge, and `cmd/dukaan/main.go`
  wires them together.
- Checkout reads stock from the database, never from the cache.
- Errors are RFC 9457 problem details, with no internals in them.
- More in [docs/what-i-built.md](docs/what-i-built.md); the Go pitfalls
  this code avoids are in [docs/gotchas.md](docs/gotchas.md).

## What's next

[docs/scaling.md](docs/scaling.md): connection pool sizing, a shared
login limiter, read replicas, and when to split out a service.
