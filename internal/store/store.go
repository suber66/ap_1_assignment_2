package store

import "sync"

type Store[K comparable, V any] struct {
	mu    sync.RWMutex
	pairs map[K]V
}

func New[K comparable, V any]() *Store[K, V] {
	return &Store[K, V]{
		pairs: make(map[K]V),
	}
}

func (s *Store[K, V]) Set(key K, value V) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pairs[key] = value
}

func (s *Store[K, V]) Snapshot() map[K]V {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data := make(map[K]V, len(s.pairs))
	for k, v := range s.pairs {
		data[k] = v
	}

	return data
}

func (s *Store[K, V]) Get(key K) (V, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.pairs[key]
	return v, ok
}

func (s *Store[K, V]) Delete(key K) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.pairs[key]
	if ok {
		delete(s.pairs, key)
	}
	return ok
}
