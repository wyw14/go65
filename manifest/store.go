package manifest

import (
	"sync"
	"example.com/go65/entry"
)

type Store struct {
	mu sync.RWMutex
	items map[string]entry.ArchiveEntry
}

func New() *Store { return &Store{items: make(map[string]entry.ArchiveEntry)} }

func (s *Store) Save(e entry.ArchiveEntry) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (entry.ArchiveEntry, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}
