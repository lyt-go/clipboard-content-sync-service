package store

import (
	"clipboard/internal/model"
)

func (s *MemoryStore) CreateExpiryRule(x *model.ExpiryRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.expiryRules {
		if exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.expiryRules[x.ID] = x
	return nil
}

func (s *MemoryStore) GetExpiryRule(id string) (*model.ExpiryRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.expiryRules[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListExpiryRules() []*model.ExpiryRule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ExpiryRule, 0, len(s.expiryRules))
	for _, x := range s.expiryRules {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateExpiryRule(x *model.ExpiryRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.expiryRules[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.expiryRules {
		if exist.ID != x.ID && exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.expiryRules[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteExpiryRule(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.expiryRules[id]; !ok {
		return ErrNotFound
	}
	delete(s.expiryRules, id)
	return nil
}