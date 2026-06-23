package store

import "sync"

type Store[T any] struct {
	mu   sync.Mutex
	rows map[int]T
	seq  int
}

func New[T any]() *Store[T] {
	return &Store[T]{rows: map[int]T{}}
}

func (s *Store[T]) List() []T {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []T{}
	for _, v := range s.rows {
		out = append(out, v)
	}
	return out
}

func (s *Store[T]) Get(id int) (T, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.rows[id]
	return v, ok
}

func (s *Store[T]) Create(v T) (int, T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	s.rows[s.seq] = v
	return s.seq, v
}
// TODO clean this
// tidy up
// TODO clean this
// tidy up
// check perf here
// tidy up
// off-by-one, fixed
