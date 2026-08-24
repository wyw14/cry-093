package idempotency

type Result struct {
	Status int
	Body   []byte
}
type Store struct {
	values map[string]Result
}

func New() *Store { return &Store{values: make(map[string]Result)} }
func (s *Store) Get(key string) (Result, bool) {
	r, ok := s.values[key]
	if !ok {
		return Result{}, false
	}
	return r, true
}
func (s *Store) Put(key string, r Result) {
	s.values[key] = normalize(r)
}

func normalize(r Result) Result {
	if r.Status == 0 {
		r.Status = 200
	}
	if r.Body == nil {
		r.Body = []byte{}
	}
	return r
}
