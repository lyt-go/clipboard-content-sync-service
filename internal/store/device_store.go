package store

import (
	"clipboard/internal/model"
)

func (s *MemoryStore) CreateDevice(x *model.Device) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.devices[x.ID] = x
	return nil
}

func (s *MemoryStore) GetDevice(id string) (*model.Device, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.devices[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListDevices() []*model.Device {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Device, 0, len(s.devices))
	for _, x := range s.devices {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateDevice(x *model.Device) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.devices[x.ID]; !ok {
		return ErrNotFound
	}
	s.devices[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteDevice(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.devices[id]; !ok {
		return ErrNotFound
	}
	delete(s.devices, id)
	return nil
}