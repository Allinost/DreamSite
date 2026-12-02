package notify

import (
	"context"
	"sync"
	"time"
)

type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]Stored
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{data: make(map[string]Stored)}
}

func (s *MemoryStore) Load(ctx context.Context, siteSlug string) (Stored, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	value, found := s.data[siteSlug]

	return value, found, nil
}

func (s *MemoryStore) Save(ctx context.Context, siteSlug string, value Stored) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	value.SiteSlug = siteSlug
	s.data[siteSlug] = value

	return nil
}

func (s *MemoryStore) MarkAlert(ctx context.Context, siteSlug string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	value, found := s.data[siteSlug]

	if !found {
		return nil
	}

	value.LastAlertAt = at
	s.data[siteSlug] = value

	return nil
}
