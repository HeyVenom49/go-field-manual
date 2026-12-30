# Go gotchas, and where dukaan handles each one

The list is Topic 55's. Each row points to the place in this code where
the gotcha could have bitten, and what the code does about it.

| Gotcha | Where in dukaan | What the code does |
|---|---|---|
| Nil interface vs nil pointer | `checkout/gotchas_test.go` | `TestNoTypedNilError` checks every success path returns a true `nil`. Planting a nil `*OutOfStockError` makes it fail with "checkout: <nil>". |
| Slices sharing memory after append | `memstore/memstore.go`, `PlaceOrder` | `o.Lines = slices.Clone(o.Lines)`: the store keeps its own copy, so the caller can't change a saved order through its slice. |
| `range` copies | `memstore/memstore.go`, `PlaceOrder` | Takes the product out of the map, changes it, and writes it back (`s.products[sku] = p`): map values are copies. |
| Closures capturing the loop variable | `checkout/quote.go` | `wg.Go(func() { … l … })` inside `for i, l := range lines` is safe since Go 1.22: each round has its own `l`. |
| `defer` arguments | `cmd/dukaan/e2e_test.go` | `defer func(c int) { auth.Cost = c }(auth.Cost)`: the argument is read when the `defer` line runs, so the old cost comes back. |
| `recover` | `internal/safe/safe.go`, `httpapi/middleware.go` | `recover()` is called directly in a deferred function, in the goroutine that might panic. A panic in a handler becomes a 500, not a crash. |
| Map order, and writes from many goroutines | `memstore/memstore.go` | One mutex guards the maps; listings use the sorted SKU index, never map order. `go test -race` runs in `make check` and CI. |
| Shadowed `err` | `catalog/csvio.go`, `ExportFile` | The deferred cleanup reads the *named* result `err`. Every `return err` inside an `if err := …` sets it, so the cleanup sees failures. |
| `break` in `select` | `receipt/outbox.go`, `Worker.Run` | Leaves the loop with `return` inside the `select`, not `break`, which would only leave the `select`. |
| Closed vs nil channels | `receipt/pool.go` | Only the sender closes `jobs`; each worker's `for j := range p.jobs` ends when it's closed. |
| Bytes vs runes | `receipt/receipt.go` | Padding counts with `utf8.RuneCountInString`: "₹" is 3 bytes but 1 character. |
| Lowercase or missing JSON tags | `httpapi/products.go` | `page.Page` has no JSON tags, so the API has `productPageJSON`. (The first version sent `"Items"`; a curl run found it, and `TestListPaging` now checks exact keys.) |
| `time.Time` with `==` | `memstore/users.go` | Compares with `now.Before(expires)`. A time read back from Postgres has a different location and no monotonic reading, so `==` against the original fails. |
| Copying a `sync.Mutex` | `memstore/memstore.go` | Every method has a pointer receiver; `go vet` (copylocks) runs in `make check`. |
| Integer overflow and division | `money/money.go` | Money is whole paise in an `int64`; `divRound` rounds half away from zero instead of trusting `/`. |
| Method sets | `memstore`, `pgstore` | Methods are on `*Store`, so it's `New()` (a pointer) that satisfies `checkout.Store`. |
| Goroutine leaks | `receipt/leak_test.go`, `checkout/quote.go` | Every goroutine has a way out: a context, a closed channel, or `WithCancelCause` when a lookup fails. The leak test counts goroutines before and after. |
