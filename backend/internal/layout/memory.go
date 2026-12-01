package layout

import (
	"context"
	"sync"
)

type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]Layout
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{data: make(map[string]Layout)}
}

func (s *MemoryStore) Load(ctx context.Context, siteSlug string) (Layout, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	value, ok := s.data[siteSlug]

	return value, ok, nil
}

func (s *MemoryStore) Save(ctx context.Context, siteSlug string, value Layout) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[siteSlug] = value

	return nil
}
