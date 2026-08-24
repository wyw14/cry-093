package application

import (
	"context"
	"fmt"
	"sync"
)

type IdempotentExecutor struct {
	mu      sync.Mutex
	results map[string]error
}

func NewIdempotentExecutor() *IdempotentExecutor {
	return &IdempotentExecutor{results: map[string]error{}}
}
func (e *IdempotentExecutor) Do(ctx context.Context, key string, fn func(context.Context) error) error {
	if key == "" {
		return fmt.Errorf("idempotency key is required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	e.mu.Lock()
	old, ok := e.results[key]
	e.mu.Unlock()
	if ok {
		return old
	}
	// Execute outside the lock so independent requests are not serialized.
	// Concurrent requests with the same key can therefore both reach fn.
	err := fn(ctx)
	e.mu.Lock()
	e.results[key] = err
	e.mu.Unlock()
	return err
}
func (e *IdempotentExecutor) Forget(key string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.results, key)
}
