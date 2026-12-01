package quota

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresHistory struct {
	pool *pgxpool.Pool
}

func NewPostgresHistory(pool *pgxpool.Pool) *PostgresHistory {
	return &PostgresHistory{pool: pool}
}

func (h *PostgresHistory) Append(ctx context.Context, siteSlug string, snapshot Snapshot) error {
	checkedAt := snapshot.CheckedAt

	if checkedAt.IsZero() {
		checkedAt = time.Now().UTC()
	}

	siteID, err := h.ensureSite(ctx, siteSlug)

	if err != nil {
		return err
	}

	_, err = h.pool.Exec(
		ctx,
		`INSERT INTO quota_snapshots
		   (site_id, source, remaining, used, granted, unlimited, currency, checked_at)
		 VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8)`,
		siteID,
		snapshot.Source,
		snapshot.Remaining,
		snapshot.Used,
		snapshot.Granted,
		snapshot.Unlimited,
		snapshot.Currency,
		checkedAt,
	)

	if err != nil {
		return fmt.Errorf("append quota snapshot: %w", err)
	}

	return nil
}

func (h *PostgresHistory) List(ctx context.Context, siteSlug string, since time.Time, limit int) ([]Snapshot, error) {
	if limit <= 0 || limit > 2000 {
		limit = 500
	}

	rows, err := h.pool.Query(
		ctx,
		`SELECT qs.source, qs.remaining, qs.used, qs.granted, qs.unlimited, qs.currency,
		        qs.checked_at
		 FROM quota_snapshots qs
		 JOIN sites s ON s.id = qs.site_id
		 WHERE s.slug = $1 AND qs.checked_at >= $2
		 ORDER BY qs.checked_at DESC
		 LIMIT $3`,
		siteSlug,
		since,
		limit,
	)

	if err != nil {
		return nil, fmt.Errorf("list quota snapshots: %w", err)
	}

	defer rows.Close()

	snapshots := make([]Snapshot, 0, limit)

	for rows.Next() {
		var snap Snapshot

		if err := rows.Scan(
			&snap.Source,
			&snap.Remaining,
			&snap.Used,
			&snap.Granted,
			&snap.Unlimited,
			&snap.Currency,
			&snap.CheckedAt,
		); err != nil {
			return nil, fmt.Errorf("scan quota snapshot: %w", err)
		}

		snapshots = append(snapshots, snap)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate quota snapshots: %w", err)
	}

	// Query returns newest first so LIMIT keeps the latest samples; charts want oldest first.
	for left, right := 0, len(snapshots)-1; left < right; left, right = left+1, right-1 {
		snapshots[left], snapshots[right] = snapshots[right], snapshots[left]
	}

	return snapshots, nil
}

func (h *PostgresHistory) ensureSite(ctx context.Context, siteSlug string) (string, error) {
	var siteID string

	err := h.pool.QueryRow(
		ctx,
		`INSERT INTO sites (slug, name) VALUES ($1, $2)
		 ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name
		 RETURNING id::text`,
		siteSlug,
		siteSlug,
	).Scan(&siteID)

	if err != nil {
		return "", fmt.Errorf("upsert quota site: %w", err)
	}

	return siteID, nil
}
