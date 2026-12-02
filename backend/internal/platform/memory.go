package platform

import (
	"context"
	"sync"
)

type MemoryStore struct {
	mu    sync.RWMutex
	value Stored
	found bool
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{}
}

func (s *MemoryStore) Load(ctx context.Context) (Stored, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.value, s.found, nil
}

func (s *MemoryStore) Save(ctx context.Context, value Stored) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.value = value
	s.found = true

	return nil
}
