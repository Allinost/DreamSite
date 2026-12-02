package quota_test

import (
	"context"
	"testing"
	"time"

	"dreamsite/backend/internal/quota"
)

func TestMemoryHistoryKeepsNewestSamples(t *testing.T) {
	history := quota.NewMemoryHistory()
	ctx := context.Background()
	now := time.Now().UTC()

	for index := 0; index < 3; index++ {
		err := history.Append(ctx, "hikari", quota.Snapshot{
			Source:    "key",
			Remaining: float64(10 - index),
			CheckedAt: now.Add(time.Duration(index-2) * time.Hour),
		})

		if err != nil {
			t.Fatalf("append: %v", err)
		}
	}

	points, err := history.List(ctx, "hikari", now.Add(-3*time.Hour), 0)

	if err != nil {
		t.Fatalf("list: %v", err)
	}

	if len(points) != 3 {
		t.Fatalf("expected 3 points, got %d", len(points))
	}

	if points[0].Remaining != 10 || points[2].Remaining != 8 {
		t.Fatalf("unexpected order: %+v", points)
	}

	limited, err := history.List(ctx, "hikari", now.Add(-3*time.Hour), 2)

	if err != nil {
		t.Fatalf("list limited: %v", err)
	}

	if len(limited) != 2 || limited[0].Remaining != 9 || limited[1].Remaining != 8 {
		t.Fatalf("limit should keep the newest samples: %+v", limited)
	}

	recent, err := history.List(ctx, "hikari", now.Add(-90*time.Minute), 0)

	if err != nil {
		t.Fatalf("list recent: %v", err)
	}

	if len(recent) != 2 || recent[0].Remaining != 9 || recent[1].Remaining != 8 {
		t.Fatalf("since filter failed: %+v", recent)
	}

	other, err := history.List(ctx, "rabbit", now.Add(-3*time.Hour), 0)

	if err != nil {
		t.Fatalf("list other site: %v", err)
	}

	if len(other) != 0 {
		t.Fatalf("history should be scoped per site: %+v", other)
	}
}

func TestMemoryHistoryFillsCheckedAt(t *testing.T) {
	history := quota.NewMemoryHistory()
	ctx := context.Background()

	if err := history.Append(ctx, "hikari", quota.Snapshot{Remaining: 1}); err != nil {
		t.Fatalf("append: %v", err)
	}

	points, err := history.List(ctx, "hikari", time.Time{}, 0)

	if err != nil || len(points) != 1 {
		t.Fatalf("list: %+v %v", points, err)
	}

	if points[0].CheckedAt.IsZero() {
		t.Fatal("checked at should be filled")
	}
}

func TestMemoryHistoryDailyAggregationAndPrune(t *testing.T) {
	history := quota.NewMemoryHistory()
	ctx := context.Background()
	base := time.Date(2026, 12, 1, 22, 0, 0, 0, time.UTC)

	for index := 0; index < 4; index++ {
		if err := history.Append(ctx, "hikari", quota.Snapshot{
			Source:    "key",
			Remaining: float64(20 - index),
			CheckedAt: base.Add(time.Duration(index) * 3 * time.Hour),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}

	daily, err := history.ListDaily(ctx, "hikari", base.AddDate(0, 0, -7), 0)

	if err != nil {
		t.Fatalf("daily: %v", err)
	}

	if len(daily) != 2 {
		t.Fatalf("expected 2 daily points, got %d", len(daily))
	}

	if daily[0].Remaining != 20 || daily[1].Remaining != 17 {
		t.Fatalf("daily should keep the last sample per day: %+v", daily)
	}

	removed, err := history.Prune(ctx, base.AddDate(0, 0, 1))

	if err != nil {
		t.Fatalf("prune: %v", err)
	}

	if removed != 4 {
		t.Fatalf("expected 4 removed, got %d", removed)
	}

	points, err := history.List(ctx, "hikari", time.Time{}, 0)

	if err != nil || len(points) != 0 {
		t.Fatalf("raw points should be pruned: %+v %v", points, err)
	}
}
