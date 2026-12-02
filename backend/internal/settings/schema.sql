CREATE TABLE IF NOT EXISTS users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text UNIQUE,
    password_hash text NOT NULL DEFAULT '',
    display_name text NOT NULL DEFAULT '',
    email_verified_at timestamptz,
    status text NOT NULL DEFAULT 'active',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE users ADD COLUMN IF NOT EXISTS password_hash text NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS email_verified_at timestamptz;
ALTER TABLE users ADD COLUMN IF NOT EXISTS status text NOT NULL DEFAULT 'active';
ALTER TABLE users ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now();

CREATE TABLE IF NOT EXISTS user_oauth_accounts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    provider text NOT NULL,
    provider_account_id text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (provider, provider_account_id)
);

CREATE INDEX IF NOT EXISTS user_oauth_accounts_user_idx ON user_oauth_accounts (user_id);

CREATE TABLE IF NOT EXISTS user_sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash text UNIQUE NOT NULL,
    user_agent text NOT NULL DEFAULT '',
    ip text NOT NULL DEFAULT '',
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS user_sessions_user_idx ON user_sessions (user_id);
CREATE INDEX IF NOT EXISTS user_sessions_expires_idx ON user_sessions (expires_at);

CREATE TABLE IF NOT EXISTS auth_tokens (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind text NOT NULL,
    token_hash text UNIQUE NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS auth_tokens_user_kind_idx ON auth_tokens (user_id, kind);

CREATE TABLE IF NOT EXISTS platform_settings (
    id integer PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    smtp_host text NOT NULL DEFAULT '',
    smtp_port text NOT NULL DEFAULT '587',
    smtp_username text NOT NULL DEFAULT '',
    smtp_password_encrypted text NOT NULL DEFAULT '',
    smtp_from text NOT NULL DEFAULT '',
    public_base_url text NOT NULL DEFAULT '',
    web_base_url text NOT NULL DEFAULT '',
    email_verification_enabled boolean NOT NULL DEFAULT false,
    github_enabled boolean NOT NULL DEFAULT false,
    github_client_id text NOT NULL DEFAULT '',
    github_client_secret_encrypted text NOT NULL DEFAULT '',
    google_enabled boolean NOT NULL DEFAULT false,
    google_client_id text NOT NULL DEFAULT '',
    google_client_secret_encrypted text NOT NULL DEFAULT '',
    auth_rate_limit integer NOT NULL DEFAULT 20,
    auth_rate_window_seconds integer NOT NULL DEFAULT 60,
    updated_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE platform_settings ADD COLUMN IF NOT EXISTS github_enabled boolean NOT NULL DEFAULT false;
ALTER TABLE platform_settings ADD COLUMN IF NOT EXISTS github_client_id text NOT NULL DEFAULT '';
ALTER TABLE platform_settings ADD COLUMN IF NOT EXISTS github_client_secret_encrypted text NOT NULL DEFAULT '';
ALTER TABLE platform_settings ADD COLUMN IF NOT EXISTS google_enabled boolean NOT NULL DEFAULT false;
ALTER TABLE platform_settings ADD COLUMN IF NOT EXISTS google_client_id text NOT NULL DEFAULT '';
ALTER TABLE platform_settings ADD COLUMN IF NOT EXISTS google_client_secret_encrypted text NOT NULL DEFAULT '';
ALTER TABLE platform_settings ADD COLUMN IF NOT EXISTS auth_rate_limit integer NOT NULL DEFAULT 20;
ALTER TABLE platform_settings ADD COLUMN IF NOT EXISTS auth_rate_window_seconds integer NOT NULL DEFAULT 60;

CREATE TABLE IF NOT EXISTS sites (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug text UNIQUE NOT NULL,
    name text NOT NULL,
    owner_user_id uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS site_members (
    site_id uuid NOT NULL REFERENCES sites (id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role text NOT NULL DEFAULT 'owner' CHECK (role IN ('owner', 'editor', 'viewer')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (site_id, user_id)
);

CREATE TABLE IF NOT EXISTS site_invitations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    site_id uuid NOT NULL REFERENCES sites (id) ON DELETE CASCADE,
    email text NOT NULL,
    role text NOT NULL DEFAULT 'editor' CHECK (role IN ('editor', 'viewer')),
    token_hash text UNIQUE NOT NULL,
    invited_by uuid REFERENCES users (id) ON DELETE SET NULL,
    expires_at timestamptz NOT NULL,
    accepted_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (site_id, email)
);

CREATE TABLE IF NOT EXISTS ai_bindings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id uuid REFERENCES users (id) ON DELETE CASCADE,
    scope text NOT NULL DEFAULT 'platform' CHECK (scope IN ('platform', 'user')),
    name text NOT NULL DEFAULT '',
    provider text NOT NULL DEFAULT 'new-api',
    auth_type text NOT NULL DEFAULT 'api_key' CHECK (auth_type IN ('api_key', 'oauth')),
    base_url text NOT NULL,
    api_key_encrypted text NOT NULL DEFAULT '',
    key_last4 text NOT NULL DEFAULT '',
    key_fingerprint text NOT NULL DEFAULT '',
    oauth_account_id text,
    oauth_refresh_token_encrypted text,
    oauth_access_token_encrypted text NOT NULL DEFAULT '',
    oauth_expires_at timestamptz,
    oauth_token_type text NOT NULL DEFAULT 'Bearer',
    oauth_scope text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'invalid', 'revoked')),
    last_verified_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE ai_bindings ADD COLUMN IF NOT EXISTS oauth_access_token_encrypted text NOT NULL DEFAULT '';
ALTER TABLE ai_bindings ADD COLUMN IF NOT EXISTS oauth_expires_at timestamptz;
ALTER TABLE ai_bindings ADD COLUMN IF NOT EXISTS oauth_token_type text NOT NULL DEFAULT 'Bearer';
ALTER TABLE ai_bindings ADD COLUMN IF NOT EXISTS oauth_scope text NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS ai_bindings_owner_idx ON ai_bindings (owner_user_id);
CREATE INDEX IF NOT EXISTS ai_bindings_fingerprint_idx ON ai_bindings (key_fingerprint);

CREATE TABLE IF NOT EXISTS site_ai_settings (
    site_id uuid PRIMARY KEY REFERENCES sites (id) ON DELETE CASCADE,
    binding_id uuid NOT NULL REFERENCES ai_bindings (id),
    model text NOT NULL,
    temperature numeric(3, 2) NOT NULL DEFAULT 0.80,
    max_tokens integer NOT NULL DEFAULT 2048,
    fallback_binding_id uuid REFERENCES ai_bindings (id),
    quota_mode text NOT NULL DEFAULT 'key',
    system_token_encrypted text NOT NULL DEFAULT '',
    system_token_last4 text NOT NULL DEFAULT '',
    new_api_user_id text NOT NULL DEFAULT '',
    oauth_authorize_url text NOT NULL DEFAULT '',
    oauth_token_url text NOT NULL DEFAULT '',
    oauth_client_id text NOT NULL DEFAULT '',
    oauth_client_secret_encrypted text NOT NULL DEFAULT '',
    oauth_client_secret_last4 text NOT NULL DEFAULT '',
    oauth_scopes text NOT NULL DEFAULT '',
    oauth_redirect_url text NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE site_ai_settings ADD COLUMN IF NOT EXISTS quota_mode text NOT NULL DEFAULT 'key';
ALTER TABLE site_ai_settings ADD COLUMN IF NOT EXISTS system_token_encrypted text NOT NULL DEFAULT '';
ALTER TABLE site_ai_settings ADD COLUMN IF NOT EXISTS system_token_last4 text NOT NULL DEFAULT '';
ALTER TABLE site_ai_settings ADD COLUMN IF NOT EXISTS new_api_user_id text NOT NULL DEFAULT '';
ALTER TABLE site_ai_settings ADD COLUMN IF NOT EXISTS oauth_authorize_url text NOT NULL DEFAULT '';
ALTER TABLE site_ai_settings ADD COLUMN IF NOT EXISTS oauth_token_url text NOT NULL DEFAULT '';
ALTER TABLE site_ai_settings ADD COLUMN IF NOT EXISTS oauth_client_id text NOT NULL DEFAULT '';
ALTER TABLE site_ai_settings ADD COLUMN IF NOT EXISTS oauth_client_secret_encrypted text NOT NULL DEFAULT '';
ALTER TABLE site_ai_settings ADD COLUMN IF NOT EXISTS oauth_client_secret_last4 text NOT NULL DEFAULT '';
ALTER TABLE site_ai_settings ADD COLUMN IF NOT EXISTS oauth_scopes text NOT NULL DEFAULT '';
ALTER TABLE site_ai_settings ADD COLUMN IF NOT EXISTS oauth_redirect_url text NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS site_identity (
    site_id uuid PRIMARY KEY REFERENCES sites (id) ON DELETE CASCADE,
    identity jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS site_layout (
    site_id uuid PRIMARY KEY REFERENCES sites (id) ON DELETE CASCADE,
    layout jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS quota_snapshots (
    id bigserial PRIMARY KEY,
    site_id uuid NOT NULL REFERENCES sites (id) ON DELETE CASCADE,
    source text NOT NULL,
    remaining double precision NOT NULL,
    used double precision NOT NULL,
    granted double precision NOT NULL,
    unlimited boolean NOT NULL DEFAULT false,
    currency text NOT NULL DEFAULT 'USD',
    checked_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS quota_snapshots_site_time_idx
    ON quota_snapshots (site_id, checked_at DESC);

CREATE TABLE IF NOT EXISTS quota_daily (
    site_id uuid NOT NULL REFERENCES sites (id) ON DELETE CASCADE,
    day date NOT NULL,
    source text NOT NULL,
    remaining double precision NOT NULL,
    used double precision NOT NULL,
    granted double precision NOT NULL,
    unlimited boolean NOT NULL DEFAULT false,
    currency text NOT NULL DEFAULT 'USD',
    samples integer NOT NULL DEFAULT 1,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (site_id, day)
);

CREATE INDEX IF NOT EXISTS quota_daily_site_day_idx
    ON quota_daily (site_id, day DESC);

CREATE TABLE IF NOT EXISTS site_notifications (
    site_id uuid PRIMARY KEY REFERENCES sites (id) ON DELETE CASCADE,
    enabled boolean NOT NULL DEFAULT false,
    low_threshold double precision NOT NULL DEFAULT 5,
    cooldown_minutes integer NOT NULL DEFAULT 60,
    webhook_url_encrypted text NOT NULL DEFAULT '',
    webhook_last4 text NOT NULL DEFAULT '',
    webhook_format text NOT NULL DEFAULT 'generic',
    email_recipients text NOT NULL DEFAULT '',
    last_alert_at timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now()
);
