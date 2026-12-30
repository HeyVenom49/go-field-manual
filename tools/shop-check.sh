#!/bin/sh
# Builds and tests every shop checkpoint in code/shop. Usage: tools/shop-check.sh [--db]
# With --db it starts two temporary containers (guide-shop-pg, guide-shop-redis),
# runs the Postgres/Redis tests too, and stops the containers when it exits.
set -e
cd "$(dirname "$0")/../code/shop" 2>/dev/null || { echo "shop: no checkpoints yet"; exit 0; }
export GOPROXY=off GOFLAGS=-mod=readonly
if [ "$1" = "--db" ]; then
  for name in guide-shop-pg guide-shop-redis; do
    if [ -n "$(docker ps -aq --filter "name=^${name}$")" ]; then
      echo "shop --db: a container named $name already exists; remove it or wait for it to stop"; exit 1
    fi
  done
  for port in 55432 56379; do
    if nc -z 127.0.0.1 "$port" 2>/dev/null; then
      echo "shop --db: port $port on 127.0.0.1 is in use; free it first"; exit 1
    fi
  done
  trap 'docker stop guide-shop-pg guide-shop-redis >/dev/null 2>&1 || true' EXIT
  docker run -d --rm --name guide-shop-pg -e POSTGRES_PASSWORD=guide -p 127.0.0.1:55432:5432 postgres:17-alpine >/dev/null
  docker run -d --rm --name guide-shop-redis -p 127.0.0.1:56379:6379 redis:7-alpine >/dev/null
  i=0
  until docker exec guide-shop-pg pg_isready -U postgres -h 127.0.0.1 >/dev/null 2>&1; do
    i=$((i+1)); [ "$i" -le 30 ] || { echo "shop --db: Postgres did not start in 30s"; exit 1; }; sleep 1
  done
  export DUKAAN_TEST_POSTGRES='postgres://postgres:guide@127.0.0.1:55432/postgres?sslmode=disable'
  export DUKAAN_TEST_REDIS='redis://127.0.0.1:56379/0'
fi
n=0
for d in part-*/; do
  [ -f "$d/go.mod" ] || continue
  d=${d%/}
  ( cd "$d"
    bad=$(gofmt -l .); [ -z "$bad" ] || { echo "$d: not gofmt'ed: $bad"; exit 1; }
    # -o into a temporary folder: a bare "go build" leaves a dukaan binary in the checkpoint.
    bin=$(mktemp -d) && go vet ./... && go build -o "$bin" ./... && rm -rf "$bin"
    out=$(go test -race -count=1 ./... 2>&1) || { echo "$d:"; echo "$out"; exit 1; }
    # With --db, the database tests must really run: a skip is a failure.
    if [ -n "${DUKAAN_TEST_POSTGRES:-}" ] && grep -rlq 'DUKAAN_TEST_' --include='*_test.go' .; then
      v=$(go test -count=1 -v $(grep -rl 'DUKAAN_TEST_' --include='*_test.go' . | xargs -n1 dirname | sort -u) 2>&1)
      if echo "$v" | grep -q -- '--- SKIP'; then echo "$d: database tests skipped:"; echo "$v" | grep -- '--- SKIP'; exit 1; fi
      echo "$d: $(echo "$v" | grep -c -- '--- PASS') database tests passed"
    fi
  )
  n=$((n+1))
done
if [ "$n" = 0 ]; then echo "shop: no checkpoints yet"; else echo "shop: $n checkpoints OK${DUKAAN_TEST_POSTGRES:+ (with Postgres and Redis)}"; fi
