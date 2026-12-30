// Worker pool: N goroutines pull jobs from one channel. Bounded concurrency,
// no matter how many jobs arrive.
package main

import (
	"fmt"
	"strings"
	"sync"
)

type Image struct {
	Index int
	Name  string
}

type Thumb struct {
	Index int
	File  string
}

func resize(img Image) Thumb { // the "expensive" work
	return Thumb{Index: img.Index, File: strings.TrimSuffix(img.Name, ".jpg") + "_200.jpg"}
}

func main() {
	images := []string{"cat.jpg", "dog.jpg", "sunset.jpg", "menu.jpg", "logo.jpg", "team.jpg", "map.jpg"}
	const workers = 3

	jobs := make(chan Image)
	results := make(chan Thumb)

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for img := range jobs {
				results <- resize(img)
			}
		})
	}

	go func() { // producer
		for i, name := range images {
			jobs <- Image{Index: i, Name: name}
		}
		close(jobs)
	}()

	go func() { // closer
		wg.Wait()
		close(results)
	}()

	out := make([]string, len(images)) // put results back in input order
	for t := range results {
		out[t.Index] = t.File
	}
	fmt.Println(workers, "workers resized", len(out), "images:")
	for _, f := range out {
		fmt.Println(" ", f)
	}
}
