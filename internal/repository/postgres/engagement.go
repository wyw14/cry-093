package postgres

import (
	"context"
	"fmt"
	"github.com/wyw14/cry-093/internal/domain/fulfillment"
	"sync"
)

type EngagementStore struct {
	mu    sync.RWMutex
	items map[string]fulfillment.Engagement
}

func NewEngagementStore() *EngagementStore {
	return &EngagementStore{items: map[string]fulfillment.Engagement{}}
}
func (s *EngagementStore) Get(ctx context.Context, id string) (fulfillment.Engagement, error) {
	if err := ctx.Err(); err != nil {
		return fulfillment.Engagement{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.items[id]
	if !ok {
		return e, fmt.Errorf("engagement %s not found", id)
	}
	return e, nil
}
func (s *EngagementStore) Put(ctx context.Context, e fulfillment.Engagement) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old, ok := s.items[e.ID]
	if ok && old.Version+1 != e.Version {
		return fmt.Errorf("optimistic version conflict")
	}
	s.items[e.ID] = e
	return nil
}
func (s *EngagementStore) Create(ctx context.Context, e fulfillment.Engagement) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[e.ID]; ok {
		return fmt.Errorf("engagement exists")
	}
	s.items[e.ID] = e
	return nil
}
