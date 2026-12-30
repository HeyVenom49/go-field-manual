# Everyday commands for the shop. Run `make` or `make check` before you push.
.PHONY: check fmt vet test race fuzz bench

check: fmt vet race

# fmt fails if any file needs gofmt, and lists them.
fmt:
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "needs gofmt:"; echo "$$out"; exit 1; fi

vet:
	go vet ./...

test:
	go test ./...

race:
	go test -race ./...

# Fuzz the CSV reader for 30 seconds. Any failure is saved under
# catalog/testdata/fuzz and becomes a normal test.
fuzz:
	go test -run '^$$' -fuzz FuzzParseCSV -fuzztime 30s ./catalog

bench:
	go test -run '^$$' -bench . -benchmem ./...
