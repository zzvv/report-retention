package report

import "sync"

type Store struct {
	mu       sync.Mutex
	archives map[string]Archive
}

func NewStore() *Store { return &Store{archives: make(map[string]Archive)} }

func (s *Store) Save(archive Archive) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.archives[archive.ID] = archive
}

func (s *Store) Get(id string) (Archive, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	archive, ok := s.archives[id]
	return archive, ok
}
