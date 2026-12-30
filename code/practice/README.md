# Practice exercises

Each folder is one exercise from `practice.html`. The function bodies are
unfinished, so every test fails until you write the code.

```sh
cd code/practice
go test ./ex01-fizzbuzz/          # one exercise
go test -v ./ex01-fizzbuzz/       # see each test case
go test -race ./ex36-parallelsum/ # concurrency exercises: also check for races
go test ./...                     # everything (all fail until solved)
```

Don't edit the `_test.go` files: they are the same tests the worked
solutions in `code/exercises` pass. Stuck? Each exercise on the page has a
hint, then the solution.
