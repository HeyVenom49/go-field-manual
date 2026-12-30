package cache

import (
	"context"
	"sync"
	"time"
)

// Memory is a Backend in a map, for tests and for running without Redis.
// It's per process: two copies of the shop don't share it.
type Memory struct {
	mu sync.Mutex
	m  map[string]entry
}

type entry struct {
	v       []byte
	expires time.Time
}

func NewMemory() *Memory { return &Memory{m: map[string]entry{}} }

func (c *Memory) Get(ctx context.Context, key string) ([]byte, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[key]
	if !ok || time.Now().After(e.expires) {
		return nil, false, nil
	}
	return e.v, true, nil
}

func (c *Memory) Set(ctx context.Context, key string, v []byte, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[key] = entry{v: v, expires: time.Now().Add(ttl)}
	return nil
}

func (c *Memory) Del(ctx context.Context, keys ...string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, k := range keys {
		delete(c.m, k)
	}
	return nil
}
