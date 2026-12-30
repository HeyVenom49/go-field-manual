// Embed an interface to decorate one method and keep the rest unchanged.
package main

import (
	"errors"
	"fmt"
)

type UserStore interface {
	Get(id int) (string, error)
	Save(id int, name string) error
}

type memStore struct{ data map[int]string }

func (m *memStore) Get(id int) (string, error) {
	name, ok := m.data[id]
	if !ok {
		return "", errors.New("not found")
	}
	return name, nil
}

func (m *memStore) Save(id int, name string) error { m.data[id] = name; return nil }

// cachedStore overrides Get with a cache. Save is promoted from the embedded store.
type cachedStore struct {
	UserStore
	cache map[int]string
	hits  int
}

func (c *cachedStore) Get(id int) (string, error) {
	if name, ok := c.cache[id]; ok {
		c.hits++
		return name, nil
	}
	name, err := c.UserStore.Get(id)
	if err == nil {
		c.cache[id] = name
	}
	return name, err
}

func main() {
	var store UserStore = &cachedStore{
		UserStore: &memStore{data: map[int]string{}},
		cache:     map[int]string{},
	}
	_ = store.Save(1, "asha") // promoted from memStore
	for range 3 {
		name, _ := store.Get(1)
		fmt.Print(name, " ")
	}
	fmt.Println("| cache hits:", store.(*cachedStore).hits)
}
