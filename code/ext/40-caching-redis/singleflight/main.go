// Cache stampede: a hot key expires and 100 requests miss at the same moment.
// Without protection, all 100 hit the database; with singleflight, one does
// and the other 99 share its result.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"
)

var dbQueries atomic.Int32

func loadProduct(id string) (string, error) {
	dbQueries.Add(1)
	time.Sleep(200 * time.Millisecond) // an expensive query
	return "product " + id, nil
}

func stampede(get func(string) (string, error)) int32 {
	dbQueries.Store(0)
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { get("42") })
	}
	wg.Wait()
	return dbQueries.Load()
}

func main() {
	fmt.Println("without singleflight, DB queries:", stampede(loadProduct))

	var group singleflight.Group
	withSF := func(id string) (string, error) {
		v, err, _ := group.Do("product:"+id, func() (any, error) { // same key → one call in flight
			return loadProduct(id)
		})
		if err != nil {
			return "", err
		}
		return v.(string), nil
	}
	fmt.Println("with singleflight,    DB queries:", stampede(withSF))
}
