package store

import "sync"

type Store struct {
	mu    sync.RWMutex
	pairs map[string]string
}

func New() *Store {
	return &Store{
		pairs: make(map[string]string),
	}
}

func (s *Store) Set(key string, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pairs[key] = value
}

func (s *Store) Snapshot() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data := make(map[string]string, len(s.pairs))
	for k, v := range s.pairs {
		data[k] = v
	}

	return data
}

func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.pairs[key]
	return v, ok
}

func (s *Store) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.pairs[key]
	if ok {
		delete(s.pairs, key)
	}
	return ok
}
