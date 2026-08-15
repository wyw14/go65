package manifest

import (
	"errors"
	"example.com/go65/entry"
)

var ErrNotFound = errors.New("archiveguard item not found")

func (s *Store) Update(id string, fn func(*entry.ArchiveEntry) error) error {
	s.mu.Lock(); defer s.mu.Unlock()
	current, ok := s.items[id]
	if !ok { return ErrNotFound }
	work := current.Clone()
	if err := fn(&work); err != nil { return err }
	s.items[id] = work.Clone()
	return nil
}
