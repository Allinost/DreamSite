package platform

import (
	"context"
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

func (s *PostgresStore) Load(ctx context.Context) (Stored, bool, error) {
	var value Stored

	err := s.pool.QueryRow(
		ctx,
		`SELECT smtp_host, smtp_port, smtp_username, smtp_password_encrypted, smtp_from,
		        public_base_url, web_base_url, email_verification_enabled,
		        github_enabled, github_client_id, github_client_secret_encrypted,
		        google_enabled, google_client_id, google_client_secret_encrypted,
		        auth_rate_limit, auth_rate_window_seconds, updated_at
		 FROM platform_settings WHERE id = 1`,
	).Scan(
		&value.SMTPHost,
		&value.SMTPPort,
		&value.SMTPUsername,
		&value.SMTPPasswordEncrypted,
		&value.SMTPFrom,
		&value.PublicBaseURL,
		&value.WebBaseURL,
		&value.EmailVerificationEnabled,
		&value.GitHubEnabled,
		&value.GitHubClientID,
		&value.GitHubClientSecretEncrypted,
		&value.GoogleEnabled,
		&value.GoogleClientID,
		&value.GoogleClientSecretEncrypted,
		&value.AuthRateLimit,
		&value.AuthRateWindowSeconds,
		&value.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return Stored{}, false, nil
	}

	if err != nil {
		return Stored{}, false, fmt.Errorf("load platform settings: %w", err)
	}

	return value, true, nil
}

func (s *PostgresStore) Save(ctx context.Context, value Stored) error {
	_, err := s.pool.Exec(
		ctx,
		`INSERT INTO platform_settings
		   (id, smtp_host, smtp_port, smtp_username, smtp_password_encrypted, smtp_from,
		    public_base_url, web_base_url, email_verification_enabled,
		    github_enabled, github_client_id, github_client_secret_encrypted,
		    google_enabled, google_client_id, google_client_secret_encrypted,
		    auth_rate_limit, auth_rate_window_seconds, updated_at)
		 VALUES (1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, now())
		 ON CONFLICT (id) DO UPDATE
		 SET smtp_host = EXCLUDED.smtp_host,
		     smtp_port = EXCLUDED.smtp_port,
		     smtp_username = EXCLUDED.smtp_username,
		     smtp_password_encrypted = EXCLUDED.smtp_password_encrypted,
		     smtp_from = EXCLUDED.smtp_from,
		     public_base_url = EXCLUDED.public_base_url,
		     web_base_url = EXCLUDED.web_base_url,
		     email_verification_enabled = EXCLUDED.email_verification_enabled,
		     github_enabled = EXCLUDED.github_enabled,
		     github_client_id = EXCLUDED.github_client_id,
		     github_client_secret_encrypted = EXCLUDED.github_client_secret_encrypted,
		     google_enabled = EXCLUDED.google_enabled,
		     google_client_id = EXCLUDED.google_client_id,
		     google_client_secret_encrypted = EXCLUDED.google_client_secret_encrypted,
		     auth_rate_limit = EXCLUDED.auth_rate_limit,
		     auth_rate_window_seconds = EXCLUDED.auth_rate_window_seconds,
		     updated_at = now()`,
		value.SMTPHost,
		value.SMTPPort,
		value.SMTPUsername,
		value.SMTPPasswordEncrypted,
		value.SMTPFrom,
		value.PublicBaseURL,
		value.WebBaseURL,
		value.EmailVerificationEnabled,
		value.GitHubEnabled,
		value.GitHubClientID,
		value.GitHubClientSecretEncrypted,
		value.GoogleEnabled,
		value.GoogleClientID,
		value.GoogleClientSecretEncrypted,
		value.AuthRateLimit,
		value.AuthRateWindowSeconds,
	)

	if err != nil {
		return fmt.Errorf("save platform settings: %w", err)
	}

	return nil
}
