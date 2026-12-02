package notify

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func (s *PostgresStore) Load(ctx context.Context, siteSlug string) (Stored, bool, error) {
	const query = `
		SELECT s.slug, n.enabled, n.low_threshold, n.cooldown_minutes,
		       n.webhook_url_encrypted, n.webhook_last4, n.webhook_format,
		       n.email_recipients, n.last_alert_at, n.updated_at
		FROM sites s
		JOIN site_notifications n ON n.site_id = s.id
		WHERE s.slug = $1`

	var (
		value       Stored
		lastAlertAt *time.Time
	)

	err := s.pool.QueryRow(ctx, query, siteSlug).Scan(
		&value.SiteSlug,
		&value.Enabled,
		&value.LowThreshold,
		&value.CooldownMinutes,
		&value.WebhookURLEncrypted,
		&value.WebhookLast4,
		&value.WebhookFormat,
		&value.EmailRecipients,
		&lastAlertAt,
		&value.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return Stored{}, false, nil
	}

	if err != nil {
		return Stored{}, false, fmt.Errorf("load notification settings: %w", err)
	}

	if lastAlertAt != nil {
		value.LastAlertAt = lastAlertAt.UTC()
	}

	return value, true, nil
}

func (s *PostgresStore) Save(ctx context.Context, siteSlug string, value Stored) error {
	siteID, err := s.ensureSite(ctx, siteSlug)

	if err != nil {
		return err
	}

	_, err = s.pool.Exec(
		ctx,
		`INSERT INTO site_notifications
		   (site_id, enabled, low_threshold, cooldown_minutes, webhook_url_encrypted,
		    webhook_last4, webhook_format, email_recipients, updated_at)
		 VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, now())
		 ON CONFLICT (site_id) DO UPDATE
		 SET enabled = EXCLUDED.enabled,
		     low_threshold = EXCLUDED.low_threshold,
		     cooldown_minutes = EXCLUDED.cooldown_minutes,
		     webhook_url_encrypted = EXCLUDED.webhook_url_encrypted,
		     webhook_last4 = EXCLUDED.webhook_last4,
		     webhook_format = EXCLUDED.webhook_format,
		     email_recipients = EXCLUDED.email_recipients,
		     updated_at = now()`,
		siteID,
		value.Enabled,
		value.LowThreshold,
		value.CooldownMinutes,
		value.WebhookURLEncrypted,
		value.WebhookLast4,
		value.WebhookFormat,
		value.EmailRecipients,
	)

	if err != nil {
		return fmt.Errorf("save notification settings: %w", err)
	}

	return nil
}

func (s *PostgresStore) MarkAlert(ctx context.Context, siteSlug string, at time.Time) error {
	_, err := s.pool.Exec(
		ctx,
		`UPDATE site_notifications n
		 SET last_alert_at = $2, updated_at = now()
		 FROM sites s
		 WHERE s.id = n.site_id AND s.slug = $1`,
		siteSlug,
		at,
	)

	if err != nil {
		return fmt.Errorf("mark notification alert: %w", err)
	}

	return nil
}

func (s *PostgresStore) ensureSite(ctx context.Context, siteSlug string) (string, error) {
	var siteID string

	err := s.pool.QueryRow(
		ctx,
		`INSERT INTO sites (slug, name) VALUES ($1, $2)
		 ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name
		 RETURNING id::text`,
		siteSlug,
		siteSlug,
	).Scan(&siteID)

	if err != nil {
		return "", fmt.Errorf("upsert notification site: %w", err)
	}

	return siteID, nil
}
