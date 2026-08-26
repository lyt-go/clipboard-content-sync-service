package store

import (
	"sync"

	"clipboard/internal/model"
)

type MemoryStore struct {
	mu sync.RWMutex
	entries map[string]*model.Entry
	groups map[string]*model.Group
	tags map[string]*model.Tag
	syncLogs map[string]*model.SyncLog
	expiryRules map[string]*model.ExpiryRule
	devices map[string]*model.Device
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		entries: make(map[string]*model.Entry),
		groups: make(map[string]*model.Group),
		tags: make(map[string]*model.Tag),
		syncLogs: make(map[string]*model.SyncLog),
		expiryRules: make(map[string]*model.ExpiryRule),
		devices: make(map[string]*model.Device),
	}
}

var _ Store = (*MemoryStore)(nil)