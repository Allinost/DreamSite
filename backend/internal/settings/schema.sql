CREATE TABLE IF NOT EXISTS users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text UNIQUE,
    display_name text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS sites (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug text UNIQUE NOT NULL,
    name text NOT NULL,
    owner_user_id uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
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
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'invalid', 'revoked')),
    last_verified_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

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
    updated_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE site_ai_settings ADD COLUMN IF NOT EXISTS quota_mode text NOT NULL DEFAULT 'key';
ALTER TABLE site_ai_settings ADD COLUMN IF NOT EXISTS system_token_encrypted text NOT NULL DEFAULT '';
ALTER TABLE site_ai_settings ADD COLUMN IF NOT EXISTS system_token_last4 text NOT NULL DEFAULT '';
ALTER TABLE site_ai_settings ADD COLUMN IF NOT EXISTS new_api_user_id text NOT NULL DEFAULT '';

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
