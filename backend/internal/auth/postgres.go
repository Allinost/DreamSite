package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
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

func (s *PostgresStore) CreateUser(ctx context.Context, email string, passwordHash string, displayName string) (User, error) {
	var user User

	err := s.pool.QueryRow(
		ctx,
		`INSERT INTO users (email, password_hash, display_name)
		 VALUES ($1, $2, $3)
		 RETURNING id::text, email, display_name, email_verified_at IS NOT NULL, created_at`,
		email,
		passwordHash,
		displayName,
	).Scan(&user.ID, &user.Email, &user.DisplayName, &user.EmailVerified, &user.CreatedAt)

	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (s *PostgresStore) FindUserByEmail(ctx context.Context, email string) (User, string, bool, error) {
	var (
		user         User
		passwordHash string
	)

	err := s.pool.QueryRow(
		ctx,
		`SELECT id::text, email, display_name, email_verified_at IS NOT NULL, created_at, password_hash
		 FROM users WHERE lower(email) = lower($1)`,
		email,
	).Scan(&user.ID, &user.Email, &user.DisplayName, &user.EmailVerified, &user.CreatedAt, &passwordHash)

	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, "", false, nil
	}

	if err != nil {
		return User{}, "", false, fmt.Errorf("find user by email: %w", err)
	}

	return user, passwordHash, true, nil
}

func (s *PostgresStore) FindUserByID(ctx context.Context, id string) (User, bool, error) {
	var user User

	err := s.pool.QueryRow(
		ctx,
		`SELECT id::text, email, display_name, email_verified_at IS NOT NULL, created_at FROM users WHERE id = $1::uuid`,
		id,
	).Scan(&user.ID, &user.Email, &user.DisplayName, &user.EmailVerified, &user.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, false, nil
	}

	if err != nil {
		return User{}, false, fmt.Errorf("find user by id: %w", err)
	}

	return user, true, nil
}

func (s *PostgresStore) CreateSession(ctx context.Context, userID string, hash string, expiresAt time.Time) error {
	_, err := s.pool.Exec(
		ctx,
		`INSERT INTO user_sessions (user_id, token_hash, expires_at)
		 VALUES ($1::uuid, $2, $3)`,
		userID,
		hash,
		expiresAt,
	)

	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}

	return nil
}

func (s *PostgresStore) FindSession(ctx context.Context, hash string) (User, bool, error) {
	var user User

	err := s.pool.QueryRow(
		ctx,
		`SELECT u.id::text, u.email, u.display_name, u.email_verified_at IS NOT NULL, u.created_at
		 FROM user_sessions s
		 JOIN users u ON u.id = s.user_id
		 WHERE s.token_hash = $1 AND s.expires_at > now()`,
		hash,
	).Scan(&user.ID, &user.Email, &user.DisplayName, &user.EmailVerified, &user.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, false, nil
	}

	if err != nil {
		return User{}, false, fmt.Errorf("find session: %w", err)
	}

	return user, true, nil
}

func (s *PostgresStore) DeleteSession(ctx context.Context, hash string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM user_sessions WHERE token_hash = $1`, hash)

	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	return nil
}

func (s *PostgresStore) ListSites(ctx context.Context, userID string) ([]Site, error) {
	rows, err := s.pool.Query(
		ctx,
		`SELECT s.id::text, s.slug, s.name, m.role, s.created_at
		 FROM site_members m
		 JOIN sites s ON s.id = m.site_id
		 WHERE m.user_id = $1::uuid
		 ORDER BY s.created_at ASC`,
		userID,
	)

	if err != nil {
		return nil, fmt.Errorf("list sites: %w", err)
	}

	defer rows.Close()

	sites := make([]Site, 0)

	for rows.Next() {
		var site Site

		if err := rows.Scan(&site.ID, &site.Slug, &site.Name, &site.Role, &site.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan site: %w", err)
		}

		sites = append(sites, site)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sites: %w", err)
	}

	return sites, nil
}

func (s *PostgresStore) CreateSite(ctx context.Context, userID string, slug string, name string) (Site, error) {
	tx, err := s.pool.Begin(ctx)

	if err != nil {
		return Site{}, fmt.Errorf("begin create site: %w", err)
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var site Site

	err = tx.QueryRow(
		ctx,
		`INSERT INTO sites (slug, name, owner_user_id)
		 VALUES ($1, $2, $3::uuid)
		 RETURNING id::text, slug, name, created_at`,
		slug,
		name,
		userID,
	).Scan(&site.ID, &site.Slug, &site.Name, &site.CreatedAt)

	if err != nil {
		return Site{}, fmt.Errorf("create site: %w", err)
	}

	_, err = tx.Exec(
		ctx,
		`INSERT INTO site_members (site_id, user_id, role)
		 VALUES ($1::uuid, $2::uuid, 'owner')`,
		site.ID,
		userID,
	)

	if err != nil {
		return Site{}, fmt.Errorf("create site membership: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return Site{}, fmt.Errorf("commit create site: %w", err)
	}

	site.Role = "owner"

	return site, nil
}

func (s *PostgresStore) SiteRole(ctx context.Context, userID string, slug string) (string, bool, error) {
	var role string

	err := s.pool.QueryRow(
		ctx,
		`SELECT m.role
		 FROM site_members m
		 JOIN sites s ON s.id = m.site_id
		 WHERE m.user_id = $1::uuid AND s.slug = $2`,
		userID,
		slug,
	).Scan(&role)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}

	if err != nil {
		return "", false, fmt.Errorf("load site role: %w", err)
	}

	return role, true, nil
}

func (s *PostgresStore) SetEmailVerified(ctx context.Context, userID string) error {
	_, err := s.pool.Exec(
		ctx,
		`UPDATE users SET email_verified_at = now(), updated_at = now() WHERE id = $1::uuid`,
		userID,
	)

	if err != nil {
		return fmt.Errorf("set email verified: %w", err)
	}

	return nil
}

func (s *PostgresStore) UpdatePassword(ctx context.Context, userID string, passwordHash string) error {
	_, err := s.pool.Exec(
		ctx,
		`UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1::uuid`,
		userID,
		passwordHash,
	)

	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}

	return nil
}

func (s *PostgresStore) CreateAuthToken(ctx context.Context, userID string, kind string, hash string, expiresAt time.Time) error {
	_, err := s.pool.Exec(
		ctx,
		`INSERT INTO auth_tokens (user_id, kind, token_hash, expires_at)
		 VALUES ($1::uuid, $2, $3, $4)`,
		userID,
		kind,
		hash,
		expiresAt,
	)

	if err != nil {
		return fmt.Errorf("create auth token: %w", err)
	}

	return nil
}

func (s *PostgresStore) ConsumeAuthToken(ctx context.Context, kind string, hash string) (string, bool, error) {
	var userID string

	err := s.pool.QueryRow(
		ctx,
		`UPDATE auth_tokens
		 SET used_at = now()
		 WHERE kind = $1 AND token_hash = $2 AND used_at IS NULL AND expires_at > now()
		 RETURNING user_id::text`,
		kind,
		hash,
	).Scan(&userID)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}

	if err != nil {
		return "", false, fmt.Errorf("consume auth token: %w", err)
	}

	return userID, true, nil
}

func (s *PostgresStore) FindUserByOAuth(ctx context.Context, provider string, accountID string) (User, bool, error) {
	var user User

	err := s.pool.QueryRow(
		ctx,
		`SELECT u.id::text, u.email, u.display_name, u.email_verified_at IS NOT NULL, u.created_at
		 FROM user_oauth_accounts a
		 JOIN users u ON u.id = a.user_id
		 WHERE a.provider = $1 AND a.provider_account_id = $2`,
		provider,
		accountID,
	).Scan(&user.ID, &user.Email, &user.DisplayName, &user.EmailVerified, &user.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, false, nil
	}

	if err != nil {
		return User{}, false, fmt.Errorf("find user by oauth: %w", err)
	}

	return user, true, nil
}

func (s *PostgresStore) LinkOAuthAccount(ctx context.Context, userID string, provider string, accountID string) error {
	_, err := s.pool.Exec(
		ctx,
		`INSERT INTO user_oauth_accounts (user_id, provider, provider_account_id)
		 VALUES ($1::uuid, $2, $3)
		 ON CONFLICT (provider, provider_account_id) DO UPDATE
		 SET user_id = EXCLUDED.user_id`,
		userID,
		provider,
		accountID,
	)

	if err != nil {
		return fmt.Errorf("link oauth account: %w", err)
	}

	return nil
}

func (s *PostgresStore) ListMembers(ctx context.Context, siteSlug string) ([]Member, error) {
	rows, err := s.pool.Query(
		ctx,
		`SELECT u.id::text, u.email, u.display_name, m.role, m.created_at
		 FROM site_members m
		 JOIN sites s ON s.id = m.site_id
		 JOIN users u ON u.id = m.user_id
		 WHERE s.slug = $1
		 ORDER BY m.created_at ASC`,
		siteSlug,
	)

	if err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}

	defer rows.Close()

	members := make([]Member, 0)

	for rows.Next() {
		var member Member

		if err := rows.Scan(&member.UserID, &member.Email, &member.DisplayName, &member.Role, &member.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan member: %w", err)
		}

		members = append(members, member)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate members: %w", err)
	}

	return members, nil
}

func (s *PostgresStore) AddMember(ctx context.Context, siteSlug string, userID string, role string) error {
	_, err := s.pool.Exec(
		ctx,
		`INSERT INTO site_members (site_id, user_id, role)
		 SELECT id, $2::uuid, $3 FROM sites WHERE slug = $1
		 ON CONFLICT (site_id, user_id) DO UPDATE SET role = EXCLUDED.role`,
		siteSlug,
		userID,
		role,
	)

	if err != nil {
		return fmt.Errorf("add member: %w", err)
	}

	return nil
}

func (s *PostgresStore) UpdateMemberRole(ctx context.Context, siteSlug string, userID string, role string) error {
	_, err := s.pool.Exec(
		ctx,
		`UPDATE site_members m
		 SET role = $3
		 FROM sites s
		 WHERE s.id = m.site_id AND s.slug = $1 AND m.user_id = $2::uuid`,
		siteSlug,
		userID,
		role,
	)

	if err != nil {
		return fmt.Errorf("update member role: %w", err)
	}

	return nil
}

func (s *PostgresStore) RemoveMember(ctx context.Context, siteSlug string, userID string) error {
	_, err := s.pool.Exec(
		ctx,
		`DELETE FROM site_members m
		 USING sites s
		 WHERE s.id = m.site_id AND s.slug = $1 AND m.user_id = $2::uuid`,
		siteSlug,
		userID,
	)

	if err != nil {
		return fmt.Errorf("remove member: %w", err)
	}

	return nil
}

func (s *PostgresStore) CreateInvitation(
	ctx context.Context,
	siteSlug string,
	email string,
	role string,
	tokenHash string,
	expiresAt time.Time,
	invitedBy string,
) error {
	var invitedByValue any

	if invitedBy != "" {
		invitedByValue = invitedBy
	}

	tag, err := s.pool.Exec(
		ctx,
		`INSERT INTO site_invitations (site_id, email, role, token_hash, invited_by, expires_at)
		 SELECT id, $2, $3, $4, $5::uuid, $6 FROM sites WHERE slug = $1
		 ON CONFLICT (site_id, email) DO UPDATE
		 SET role = EXCLUDED.role,
		     token_hash = EXCLUDED.token_hash,
		     invited_by = EXCLUDED.invited_by,
		     expires_at = EXCLUDED.expires_at,
		     accepted_at = NULL,
		     created_at = now()`,
		siteSlug,
		email,
		role,
		tokenHash,
		invitedByValue,
		expiresAt,
	)

	if err != nil {
		return fmt.Errorf("create invitation: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("site not found")
	}

	return nil
}

func (s *PostgresStore) ListInvitations(ctx context.Context, siteSlug string) ([]Invitation, error) {
	rows, err := s.pool.Query(
		ctx,
		`SELECT i.id::text, s.slug, s.name, i.email, i.role, i.expires_at, i.created_at
		 FROM site_invitations i
		 JOIN sites s ON s.id = i.site_id
		 WHERE s.slug = $1 AND i.accepted_at IS NULL AND i.expires_at > now()
		 ORDER BY i.created_at DESC`,
		siteSlug,
	)

	if err != nil {
		return nil, fmt.Errorf("list invitations: %w", err)
	}

	defer rows.Close()

	invitations := make([]Invitation, 0)

	for rows.Next() {
		var invitation Invitation

		if err := rows.Scan(
			&invitation.ID,
			&invitation.SiteSlug,
			&invitation.SiteName,
			&invitation.Email,
			&invitation.Role,
			&invitation.ExpiresAt,
			&invitation.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan invitation: %w", err)
		}

		invitations = append(invitations, invitation)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate invitations: %w", err)
	}

	return invitations, nil
}

func (s *PostgresStore) FindInvitation(ctx context.Context, tokenHash string) (Invitation, bool, error) {
	var invitation Invitation

	err := s.pool.QueryRow(
		ctx,
		`SELECT i.id::text, s.slug, s.name, i.email, i.role, i.expires_at, i.created_at
		 FROM site_invitations i
		 JOIN sites s ON s.id = i.site_id
		 WHERE i.token_hash = $1 AND i.accepted_at IS NULL AND i.expires_at > now()`,
		tokenHash,
	).Scan(
		&invitation.ID,
		&invitation.SiteSlug,
		&invitation.SiteName,
		&invitation.Email,
		&invitation.Role,
		&invitation.ExpiresAt,
		&invitation.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return Invitation{}, false, nil
	}

	if err != nil {
		return Invitation{}, false, fmt.Errorf("find invitation: %w", err)
	}

	return invitation, true, nil
}

func (s *PostgresStore) AcceptInvitation(ctx context.Context, tokenHash string, userID string) (string, error) {
	tx, err := s.pool.Begin(ctx)

	if err != nil {
		return "", fmt.Errorf("begin accept invitation: %w", err)
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var (
		siteID string
		slug   string
		role   string
		email  string
	)

	err = tx.QueryRow(
		ctx,
		`SELECT i.site_id::text, s.slug, i.role, i.email
		 FROM site_invitations i
		 JOIN sites s ON s.id = i.site_id
		 WHERE i.token_hash = $1 AND i.accepted_at IS NULL AND i.expires_at > now()`,
		tokenHash,
	).Scan(&siteID, &slug, &role, &email)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("邀请链接无效或已过期")
	}

	if err != nil {
		return "", fmt.Errorf("load invitation: %w", err)
	}

	var userEmail string

	if err := tx.QueryRow(ctx, `SELECT email FROM users WHERE id = $1::uuid`, userID).Scan(&userEmail); err != nil {
		return "", fmt.Errorf("load invited user: %w", err)
	}

	if !strings.EqualFold(userEmail, email) {
		return "", fmt.Errorf("请使用被邀请的邮箱登录")
	}

	_, err = tx.Exec(
		ctx,
		`INSERT INTO site_members (site_id, user_id, role)
		 VALUES ($1::uuid, $2::uuid, $3)
		 ON CONFLICT (site_id, user_id) DO UPDATE SET role = EXCLUDED.role`,
		siteID,
		userID,
		role,
	)

	if err != nil {
		return "", fmt.Errorf("add invited member: %w", err)
	}

	_, err = tx.Exec(
		ctx,
		`UPDATE site_invitations SET accepted_at = now() WHERE token_hash = $1`,
		tokenHash,
	)

	if err != nil {
		return "", fmt.Errorf("mark invitation accepted: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("commit accept invitation: %w", err)
	}

	return slug, nil
}
