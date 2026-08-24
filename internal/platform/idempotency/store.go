package idempotency

import "sync"

type Result struct {
	Status int
	Body   []byte
}
type Store struct {
	mu     sync.Mutex
	values map[string]Result
}

func New() *Store { return &Store{values: make(map[string]Result)} }
func (s *Store) Get(key string) (Result, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.values[key]
	if !ok {
		return Result{}, false
	}
	r.Body = append([]byte(nil), r.Body...)
	return r, true
}
func (s *Store) Put(key string, r Result) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.values[key]; ok {
		return
	}
	r.Body = append([]byte(nil), r.Body...)
	s.values[key] = r
}
