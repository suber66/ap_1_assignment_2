package store

type Store struct {
	pairs map[string]string
}

func New() *Store {
	return &Store{
		pairs: make(map[string]string),
	}
}

func (s *Store) Set(key string, value string) {
	s.pairs[key] = value
}

func (s Store) GetAllPairs() map[string]string {
	return s.pairs
}

func (s Store) GetOnePair(key string) (string, bool) {
	v, ok := s.pairs[key]
	return v, ok
}

func (s Store) DeletePair(key string) bool {
	_, ok := s.pairs[key]
	if ok {
		delete(s.pairs, key)
	}
	return ok
}
