package outbox

import (
	"context"
	"time"
)

type Event struct {
	ID, Topic, Payload string
	Attempts           int
	NextAt             time.Time
}
type Sink interface {
	Deliver(context.Context, Event) error
}
type Worker struct {
	Sink        Sink
	MaxAttempts int
	Backoff     time.Duration
}

func (w Worker) Run(ctx context.Context, events <-chan Event) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case event, ok := <-events:
			if !ok {
				return nil
			}
			if err := w.deliver(ctx, event); err != nil {
				return err
			}
		}
	}
}
func (w Worker) deliver(ctx context.Context, event Event) error {
	attempts := event.Attempts
	if attempts < 0 {
		attempts = 0
	}
	for attempts < w.MaxAttempts {
		if err := w.Sink.Deliver(ctx, event); err == nil {
			return nil
		}
		attempts++
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.Backoff * time.Duration(attempts)):
		}
	}
	return context.DeadlineExceeded
}
