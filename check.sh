#!/bin/sh
# Runs every check for the guide. Usage: ./check.sh [--browser] [--db]
# --db also runs the shop's Postgres/Redis tests in temporary Docker containers.
set -e
cd "$(dirname "$0")"
browser=; db=
for a in "$@"; do case "$a" in --browser) browser=1;; --db) db=--db;; *) echo "unknown option $a"; exit 2;; esac; done
export GOPROXY=off
echo "== JS unit tests";        bun test tests/js 2>&1 | tail -3
echo "== Go examples";          (cd code && test -z "$(gofmt -l .)" && go vet ./... && go build ./... && echo "gofmt, vet, build OK")
echo "== Go tests";           (cd code && out=$(go test -count=1 ./... 2>&1) || { echo "$out"; exit 1; }; echo "go test OK")
echo "== practice";             (cd code/practice && test -z "$(gofmt -l .)" && want=$(find . -maxdepth 1 -type d -name 'ex*' | wc -l | tr -d ' ') && if [ "$want" -gt 0 ]; then go vet ./... && n=$(go test -count=1 ./... 2>&1 | grep -c '^FAIL	' || true); else n=0; fi && [ "$n" = "$want" ] || { echo "starters: $n of $want fail their tests; every starter must fail until solved"; exit 1; } && echo "starters: $n/$want fail their tests, as they should")
echo "== ext module (offline)"; (cd code/ext && export GOPROXY=off GOFLAGS=-mod=readonly && go vet ./... && go build ./... && { out=$(go test -count=1 ./... 2>&1) || { echo "$out"; exit 1; }; } && echo "ext vet, build, test OK")
echo "== shop checkpoints";     tools/shop-check.sh $db
echo "== sitekit tests";        (cd tools && go vet ./... && go test ./... | tail -1)
echo "== embed code + output";  (cd tools && go run ./sitekit embed -root ..)
echo "== search index";         (cd tools && go run ./sitekit index -root ..)
echo "== interview data";       (cd tools && go run ./sitekit qa -root ..)
echo "== site check";           (cd tools && go run ./sitekit check -root ..)
if [ -n "$browser" ]; then
  echo "== browser (file://)";  bun tools/browser/check.js index.html topics/[0-9]*.html $(ls cheatsheet.html interview.html practice.html project.html 2>/dev/null)
fi
