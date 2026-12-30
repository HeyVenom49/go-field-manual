// A job queue: a buffered channel feeds a fixed number of email workers,
// and results come back on another channel.
package main

import (
	"fmt"
	"slices"
	"strings"
	"sync"
)

type Job struct {
	ID int
	To string
}

type Result struct {
	JobID  int
	Worker int
	Err    string
}

func worker(id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for j := range jobs { // keeps taking jobs until the channel is closed
		r := Result{JobID: j.ID, Worker: id}
		if !strings.Contains(j.To, "@") {
			r.Err = "invalid address"
		}
		results <- r
	}
}

func main() {
	jobs := make(chan Job, 10)
	results := make(chan Result, 10)

	var wg sync.WaitGroup
	for w := 1; w <= 3; w++ { // 3 workers share one queue
		wg.Add(1)
		go worker(w, jobs, results, &wg)
	}

	for i, to := range []string{"asha@x.io", "ravi@x.io", "broken", "meera@x.io", "dev@x.io"} {
		jobs <- Job{ID: i + 1, To: to}
	}
	close(jobs) // no more jobs: workers' range loops end

	go func() {
		wg.Wait()      // when all workers are done...
		close(results) // ...close results so the loop below ends
	}()

	var lines []string
	for r := range results {
		status := "sent"
		if r.Err != "" {
			status = "failed: " + r.Err
		}
		lines = append(lines, fmt.Sprintf("job %d %s", r.JobID, status)) // which worker varies: not printed
	}
	slices.Sort(lines)
	fmt.Println(strings.Join(lines, "\n"))
}
