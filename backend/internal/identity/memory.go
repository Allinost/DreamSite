package identity

import (
	"context"
	"sync"
)

type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]Identity
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{data: make(map[string]Identity)}
}

func (s *MemoryStore) Load(ctx context.Context, siteSlug string) (Identity, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	value, ok := s.data[siteSlug]

	return value, ok, nil
}

func (s *MemoryStore) Save(ctx context.Context, siteSlug string, value Identity) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[siteSlug] = value

	return nil
}
