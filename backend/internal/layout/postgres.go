package layout

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func (s *PostgresStore) Load(ctx context.Context, siteSlug string) (Layout, bool, error) {
	const query = `
		SELECT sl.layout
		FROM sites s
		JOIN site_layout sl ON sl.site_id = s.id
		WHERE s.slug = $1
	`

	var raw []byte
	err := s.pool.QueryRow(ctx, query, siteSlug).Scan(&raw)

	if errors.Is(err, pgx.ErrNoRows) {
		return Layout{}, false, nil
	}

	if err != nil {
		return Layout{}, false, fmt.Errorf("load site layout: %w", err)
	}

	var value Layout

	if err := json.Unmarshal(raw, &value); err != nil {
		return Layout{}, false, fmt.Errorf("decode site layout: %w", err)
	}

	return value, true, nil
}

func (s *PostgresStore) Save(ctx context.Context, siteSlug string, value Layout) error {
	raw, err := json.Marshal(value)

	if err != nil {
		return fmt.Errorf("encode site layout: %w", err)
	}

	tx, err := s.pool.Begin(ctx)

	if err != nil {
		return fmt.Errorf("begin layout transaction: %w", err)
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var siteID string

	err = tx.QueryRow(
		ctx,
		`INSERT INTO sites (slug, name) VALUES ($1, $2)
		 ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name
		 RETURNING id::text`,
		siteSlug,
		siteSlug,
	).Scan(&siteID)

	if err != nil {
		return fmt.Errorf("upsert layout site: %w", err)
	}

	_, err = tx.Exec(
		ctx,
		`INSERT INTO site_layout (site_id, layout, updated_at)
		 VALUES ($1::uuid, $2::jsonb, now())
		 ON CONFLICT (site_id) DO UPDATE
		 SET layout = EXCLUDED.layout, updated_at = now()`,
		siteID,
		string(raw),
	)

	if err != nil {
		return fmt.Errorf("upsert site layout: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit layout transaction: %w", err)
	}

	return nil
}
