package settings

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schemaFS embed.FS

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(ctx context.Context, databaseURL string) (*PostgresStore, error) {
	config, err := pgxpool.ParseConfig(databaseURL)

	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)

	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	schema, err := schemaFS.ReadFile("schema.sql")

	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("read schema: %w", err)
	}

	if _, err := pool.Exec(ctx, string(schema)); err != nil {
		pool.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}

	return &PostgresStore{pool: pool}, nil
}

func (s *PostgresStore) Close() {
	s.pool.Close()
}

// Pool lets other stores share the same connection pool.
func (s *PostgresStore) Pool() *pgxpool.Pool {
	return s.pool
}

func (s *PostgresStore) Load(ctx context.Context, siteSlug string) (Stored, bool, error) {
	const query = `
		SELECT s.slug, b.provider, b.base_url, b.api_key_encrypted, b.key_last4, b.key_fingerprint,
		       sa.model, sa.quota_mode, sa.system_token_encrypted, sa.system_token_last4,
		       sa.new_api_user_id, sa.updated_at
		FROM sites s
		JOIN site_ai_settings sa ON sa.site_id = s.id
		JOIN ai_bindings b ON b.id = sa.binding_id
		WHERE s.slug = $1
	`

	var value Stored
	err := s.pool.QueryRow(ctx, query, siteSlug).Scan(
		&value.SiteSlug,
		&value.Provider,
		&value.BaseURL,
		&value.APIKeyEncrypted,
		&value.KeyLast4,
		&value.KeyFingerprint,
		&value.Model,
		&value.QuotaMode,
		&value.SystemTokenEncrypted,
		&value.SystemTokenLast4,
		&value.NewAPIUserID,
		&value.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return Stored{}, false, nil
	}

	if err != nil {
		return Stored{}, false, fmt.Errorf("load AI settings: %w", err)
	}

	return value, true, nil
}

func (s *PostgresStore) Save(ctx context.Context, siteSlug string, value Stored) error {
	tx, err := s.pool.Begin(ctx)

	if err != nil {
		return fmt.Errorf("begin settings transaction: %w", err)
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
		return fmt.Errorf("upsert site: %w", err)
	}

	var bindingID string

	err = tx.QueryRow(
		ctx,
		`SELECT binding_id::text FROM site_ai_settings WHERE site_id = $1::uuid`,
		siteID,
	).Scan(&bindingID)

	switch {
	case errors.Is(err, pgx.ErrNoRows):
		err = tx.QueryRow(
			ctx,
			`INSERT INTO ai_bindings
			   (scope, name, provider, auth_type, base_url, api_key_encrypted, key_last4, key_fingerprint, status)
			 VALUES ('platform', $1, $2, 'api_key', $3, $4, $5, $6, 'active')
			 RETURNING id::text`,
			"site:"+siteSlug,
			value.Provider,
			value.BaseURL,
			value.APIKeyEncrypted,
			value.KeyLast4,
			value.KeyFingerprint,
		).Scan(&bindingID)

		if err != nil {
			return fmt.Errorf("insert AI binding: %w", err)
		}

	case err != nil:
		return fmt.Errorf("load site binding: %w", err)

	default:
		_, err = tx.Exec(
			ctx,
			`UPDATE ai_bindings
			 SET provider = $1, base_url = $2, api_key_encrypted = $3, key_last4 = $4,
			     key_fingerprint = $5, status = 'active', updated_at = now()
			 WHERE id = $6::uuid`,
			value.Provider,
			value.BaseURL,
			value.APIKeyEncrypted,
			value.KeyLast4,
			value.KeyFingerprint,
			bindingID,
		)

		if err != nil {
			return fmt.Errorf("update AI binding: %w", err)
		}
	}

	_, err = tx.Exec(
		ctx,
		`INSERT INTO site_ai_settings
		   (site_id, binding_id, model, quota_mode, system_token_encrypted, system_token_last4,
		    new_api_user_id, updated_at)
		 VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, now())
		 ON CONFLICT (site_id) DO UPDATE
		 SET binding_id = EXCLUDED.binding_id, model = EXCLUDED.model,
		     quota_mode = EXCLUDED.quota_mode,
		     system_token_encrypted = EXCLUDED.system_token_encrypted,
		     system_token_last4 = EXCLUDED.system_token_last4,
		     new_api_user_id = EXCLUDED.new_api_user_id,
		     updated_at = now()`,
		siteID,
		bindingID,
		value.Model,
		value.QuotaMode,
		value.SystemTokenEncrypted,
		value.SystemTokenLast4,
		value.NewAPIUserID,
	)

	if err != nil {
		return fmt.Errorf("upsert site AI settings: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit settings transaction: %w", err)
	}

	return nil
}
