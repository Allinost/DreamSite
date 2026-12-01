package identity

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

func (s *PostgresStore) Load(ctx context.Context, siteSlug string) (Identity, bool, error) {
	const query = `
		SELECT si.identity
		FROM sites s
		JOIN site_identity si ON si.site_id = s.id
		WHERE s.slug = $1
	`

	var raw []byte
	err := s.pool.QueryRow(ctx, query, siteSlug).Scan(&raw)

	if errors.Is(err, pgx.ErrNoRows) {
		return Identity{}, false, nil
	}

	if err != nil {
		return Identity{}, false, fmt.Errorf("load site identity: %w", err)
	}

	var value Identity

	if err := json.Unmarshal(raw, &value); err != nil {
		return Identity{}, false, fmt.Errorf("decode site identity: %w", err)
	}

	return value, true, nil
}

func (s *PostgresStore) Save(ctx context.Context, siteSlug string, value Identity) error {
	raw, err := json.Marshal(value)

	if err != nil {
		return fmt.Errorf("encode site identity: %w", err)
	}

	tx, err := s.pool.Begin(ctx)

	if err != nil {
		return fmt.Errorf("begin identity transaction: %w", err)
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
		return fmt.Errorf("upsert identity site: %w", err)
	}

	_, err = tx.Exec(
		ctx,
		`INSERT INTO site_identity (site_id, identity, updated_at)
		 VALUES ($1::uuid, $2::jsonb, now())
		 ON CONFLICT (site_id) DO UPDATE
		 SET identity = EXCLUDED.identity, updated_at = now()`,
		siteID,
		string(raw),
	)

	if err != nil {
		return fmt.Errorf("upsert site identity: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit identity transaction: %w", err)
	}

	return nil
}
