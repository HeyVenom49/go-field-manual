package cache

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"
	"time"
)

// Runs against a real Redis with ./check.sh --db; skipped otherwise.
func TestRedisBackend(t *testing.T) {
	url := os.Getenv("DUKAAN_TEST_REDIS")
	if url == "" {
		t.Skip("DUKAAN_TEST_REDIS not set")
	}
	b := make([]byte, 4)
	rand.Read(b)
	r, err := NewRedis(url, "test-"+hex.EncodeToString(b)+":") // own key prefix: tests don't collide
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ctx := context.Background()
	if err := r.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := r.Get(ctx, "k"); ok || err != nil {
		t.Fatalf("empty: ok=%v err=%v", ok, err)
	}
	if err := r.Set(ctx, "k", []byte("v1"), time.Minute); err != nil {
		t.Fatal(err)
	}
	if v, ok, err := r.Get(ctx, "k"); !ok || err != nil || string(v) != "v1" {
		t.Errorf("Get = %q %v %v", v, ok, err)
	}
	if err := r.Del(ctx, "k"); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := r.Get(ctx, "k"); ok {
		t.Error("still there after Del")
	}
	r.Set(ctx, "short", []byte("x"), 100*time.Millisecond)
	time.Sleep(300 * time.Millisecond)
	if _, ok, _ := r.Get(ctx, "short"); ok {
		t.Error("still there after its TTL")
	}
}
