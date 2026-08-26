package store

import (
	"clipboard/internal/model"
)

func (s *MemoryStore) CreateSyncLog(x *model.SyncLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.syncLogs[x.ID] = x
	return nil
}

func (s *MemoryStore) GetSyncLog(id string) (*model.SyncLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.syncLogs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListSyncLogs() []*model.SyncLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.SyncLog, 0, len(s.syncLogs))
	for _, x := range s.syncLogs {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateSyncLog(x *model.SyncLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.syncLogs[x.ID]; !ok {
		return ErrNotFound
	}
	s.syncLogs[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteSyncLog(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.syncLogs[id]; !ok {
		return ErrNotFound
	}
	delete(s.syncLogs, id)
	return nil
}