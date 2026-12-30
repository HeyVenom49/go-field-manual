package cache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// Redis is a Backend on a Redis server, shared by every copy of the shop.
type Redis struct {
	c      *redis.Client
	prefix string
}

// NewRedis connects to a URL like redis://localhost:6379/0. prefix goes
// in front of every key, so several apps can share one Redis.
func NewRedis(url, prefix string) (*Redis, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	// Short timeouts: a slow cache is worse than no cache, because the
	// shop falls back to the store on any error.
	opt.DialTimeout = time.Second
	opt.ReadTimeout = 200 * time.Millisecond
	opt.WriteTimeout = 200 * time.Millisecond
	return &Redis{c: redis.NewClient(opt), prefix: prefix}, nil
}

func (r *Redis) Get(ctx context.Context, key string) ([]byte, bool, error) {
	v, err := r.c.Get(ctx, r.prefix+key).Bytes()
	if errors.Is(err, redis.Nil) { // redis.Nil means "no such key"
		return nil, false, nil
	}
	return v, err == nil, err
}

func (r *Redis) Set(ctx context.Context, key string, v []byte, ttl time.Duration) error {
	return r.c.Set(ctx, r.prefix+key, v, ttl).Err()
}

func (r *Redis) Del(ctx context.Context, keys ...string) error {
	full := make([]string, len(keys))
	for i, k := range keys {
		full[i] = r.prefix + k
	}
	return r.c.Del(ctx, full...).Err()
}

func (r *Redis) Ping(ctx context.Context) error { return r.c.Ping(ctx).Err() }

func (r *Redis) Close() error { return r.c.Close() }
