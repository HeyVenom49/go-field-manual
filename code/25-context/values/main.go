// context values carry request-scoped data (request ID, authenticated user)
// across API boundaries. Use an unexported key type to avoid collisions.
package main

import (
	"context"
	"fmt"
)

type ctxKey int // unexported: no other package can create the same key

const (
	requestIDKey ctxKey = iota
	userKey
)

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string) // comma-ok: missing key → ""
	return id
}

func WithUser(ctx context.Context, user string) context.Context {
	return context.WithValue(ctx, userKey, user)
}

func User(ctx context.Context) (string, bool) {
	u, ok := ctx.Value(userKey).(string)
	return u, ok
}

// Deep in the call stack, a repository logs with the request ID.
func saveOrder(ctx context.Context, item string) {
	user, _ := User(ctx)
	fmt.Printf("[req=%s user=%s] saving order for %s\n", RequestID(ctx), user, item)
}

func main() {
	ctx := WithRequestID(context.Background(), "req-7f3a") // set by middleware
	ctx = WithUser(ctx, "asha")                            // set by auth middleware
	saveOrder(ctx, "keyboard")

	_, ok := User(context.Background())
	fmt.Println("user present on an empty context:", ok)
}
