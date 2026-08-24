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
	if old, ok := e.results[key]; ok {
		e.mu.Unlock()
		return old
	}
	e.mu.Unlock()
	err := fn(ctx)
	e.mu.Lock()
	if _, exists := e.results[key]; !exists {
		e.results[key] = err
	}
	stored := e.results[key]
	e.mu.Unlock()
	return stored
}
func (e *IdempotentExecutor) Forget(key string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.results, key)
}
