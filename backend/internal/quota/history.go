package quota

import (
	"context"
	"sort"
	"sync"
	"time"
)

// RetentionDays is how long raw samples are kept. Older data is aggregated into
// daily points so long-range charts still work without unbounded table growth.
const RetentionDays = 30

type HistoryStore interface {
	Append(ctx context.Context, siteSlug string, snapshot Snapshot) error
	List(ctx context.Context, siteSlug string, since time.Time, limit int) ([]Snapshot, error)
	ListDaily(ctx context.Context, siteSlug string, since time.Time, limit int) ([]Snapshot, error)
	Prune(ctx context.Context, before time.Time) (int64, error)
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

func (h *MemoryHistory) ListDaily(ctx context.Context, siteSlug string, since time.Time, limit int) ([]Snapshot, error) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	byDay := make(map[string]Snapshot)

	for _, item := range h.data[siteSlug] {
		if item.CheckedAt.Before(since) {
			continue
		}

		byDay[item.CheckedAt.UTC().Format("2006-01-02")] = item
	}

	days := make([]string, 0, len(byDay))

	for day := range byDay {
		days = append(days, day)
	}

	sort.Strings(days)

	result := make([]Snapshot, 0, len(days))

	for _, day := range days {
		result = append(result, byDay[day])
	}

	if limit > 0 && len(result) > limit {
		result = result[len(result)-limit:]
	}

	return result, nil
}

func (h *MemoryHistory) Prune(ctx context.Context, before time.Time) (int64, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	var removed int64

	for siteSlug, items := range h.data {
		kept := make([]Snapshot, 0, len(items))

		for _, item := range items {
			if item.CheckedAt.Before(before) {
				removed++
				continue
			}

			kept = append(kept, item)
		}

		if len(kept) == 0 {
			delete(h.data, siteSlug)
			continue
		}

		h.data[siteSlug] = kept
	}

	return removed, nil
}
