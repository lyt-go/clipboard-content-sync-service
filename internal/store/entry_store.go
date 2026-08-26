package store

import (
	"clipboard/internal/model"
)

func (s *MemoryStore) CreateEntry(x *model.Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[x.ID] = x
	return nil
}

func (s *MemoryStore) GetEntry(id string) (*model.Entry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.entries[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListEntries() []*model.Entry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Entry, 0, len(s.entries))
	for _, x := range s.entries {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateEntry(x *model.Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.entries[x.ID]; !ok {
		return ErrNotFound
	}
	s.entries[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteEntry(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.entries[id]; !ok {
		return ErrNotFound
	}
	delete(s.entries, id)
	return nil
}