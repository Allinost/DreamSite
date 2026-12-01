package quota

import (
	"context"
	"sync"
	"time"
)

type HistoryStore interface {
	Append(ctx context.Context, siteSlug string, snapshot Snapshot) error
	List(ctx context.Context, siteSlug string, since time.Time, limit int) ([]Snapshot, error)
}

const maxMemorySnapshots = 2000

type MemoryHistory struct {
	mu   sync.RWMutex
	data map[string][]Snapshot
}

func NewMemoryHistory() *MemoryHistory {
	return &MemoryHistory{data: make(map[string][]Snapshot)}
}

func (h *MemoryHistory) Append(ctx context.Context, siteSlug string, snapshot Snapshot) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if snapshot.CheckedAt.IsZero() {
		snapshot.CheckedAt = time.Now().UTC()
	}

	h.data[siteSlug] = append(h.data[siteSlug], snapshot)

	if len(h.data[siteSlug]) > maxMemorySnapshots {
		h.data[siteSlug] = h.data[siteSlug][len(h.data[siteSlug])-maxMemorySnapshots:]
	}

	return nil
}

func (h *MemoryHistory) List(ctx context.Context, siteSlug string, since time.Time, limit int) ([]Snapshot, error) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	items := h.data[siteSlug]
	result := make([]Snapshot, 0, len(items))

	for _, item := range items {
		if item.CheckedAt.Before(since) {
			continue
		}

		result = append(result, item)
	}

	if limit > 0 && len(result) > limit {
		result = result[len(result)-limit:]
	}

	return result, nil
}
