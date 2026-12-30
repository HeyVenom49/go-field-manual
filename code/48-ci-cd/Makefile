# The same checks, runnable locally before pushing: make check
VERSION ?= $(shell git describe --tags --always --dirty)

.PHONY: check test lint build

check: lint test

lint:
	test -z "$$(gofmt -l .)"
	go vet ./...
	go run honnef.co/go/tools/cmd/staticcheck@latest ./...

test:
	go test -race -shuffle=on ./...

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=$(VERSION)" -o bin/shortener ./cmd/shortener
