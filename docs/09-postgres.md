# 09 · PostgreSQL 设计

> 当前状态：管理功能已经落了一套**可运行的最小 schema**，位于
> `backend/internal/settings/schema.sql`，API 启动时自动执行（幂等）。
> 其余业务表仍是规划，后续用 goose 迁移逐个补。

## 1. 当前实际表（管理 AI 配置）

```text
users
  │ 1
  ├── N user_sessions        # HttpOnly Cookie 会话
  │
  │ N
site_members ──N── sites ──1── site_ai_settings ──N── ai_bindings
  ├──1── site_identity      # 使用者 / 角色 / 欢迎语
  ├──1── site_layout        # 首页模块顺序 / 大小 / 显隐
  ├──1── site_notifications # 低余额通知
  └──N── quota_snapshots / quota_daily
```

### users

| 列 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid pk | 用户 |
| email | text unique | 登录邮箱 |
| password_hash | text | PBKDF2-SHA256，格式 `pbkdf2-sha256$iter$salt$hash` |
| display_name | text | 显示名 |
| email_verified_at | timestamptz | 邮箱验证时间（预留） |
| status | text | 默认 `active` |
| created_at / updated_at | timestamptz | 时间戳 |

### user_sessions

| 列 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid pk | 会话 |
| user_id | uuid fk users | 用户 |
| token_hash | text unique | Cookie token 的 SHA-256 |
| expires_at | timestamptz | 默认 30 天 |
| created_at / last_seen_at | timestamptz | 时间戳 |

### auth_tokens

| 列 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid pk | 一次性 token |
| user_id | uuid fk users | 用户 |
| kind | text | `verify_email` / `reset_password` |
| token_hash | text unique | token 的 SHA-256 |
| expires_at | timestamptz | 验证 24h / 重置 30m |
| used_at | timestamptz | 使用后写入，保证单次有效 |
| created_at | timestamptz | 创建时间 |

### site_members

| 列 | 类型 | 说明 |
| --- | --- | --- |
| site_id | uuid fk sites | 站点 |
| user_id | uuid fk users | 用户 |
| role | text | `owner` / `editor` / `viewer` |
| created_at | timestamptz | 创建时间 |

主键 `(site_id, user_id)`。当前注册与创建站点都会自动写入 `owner`；`editor` / `viewer` 权限待后续接入。

### platform_settings

| 列 | 类型 | 说明 |
| --- | --- | --- |
| id | integer pk | 固定为 1，单例 |
| smtp_host / smtp_port | text | SMTP 主机与端口 |
| smtp_username | text | SMTP 用户名 |
| smtp_password_encrypted | text | SMTP 密码密文 |
| smtp_from | text | 发件人 |
| public_base_url / web_base_url | text | OAuth 回调与邮件链接使用的公开地址 |
| email_verification_enabled | boolean | 邮箱验证开关 |
| github_enabled / github_client_id / github_client_secret_encrypted | boolean/text/text | GitHub 登录 |
| google_enabled / google_client_id / google_client_secret_encrypted | boolean/text/text | Google 登录 |
| auth_rate_limit / auth_rate_window_seconds | integer | 登录限流次数与窗口 |
| updated_at | timestamptz | 更新时间 |

平台设置只允许携带 `X-Admin-Token` 的请求读写，站点 owner 会话访问会返回 403。

### user_oauth_accounts

| 列 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid pk | 绑定 |
| user_id | uuid fk users | 用户 |
| provider | text | `github` / `google` |
| provider_account_id | text | 供应商用户 ID |
| created_at | timestamptz | 创建时间 |

唯一键 `(provider, provider_account_id)`。OAuth 登录按该表匹配用户；没有绑定时按邮箱匹配，仍没有则创建新用户并生成默认站点。

### site_invitations

| 列 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid pk | 邀请 |
| site_id | uuid fk sites | 站点 |
| email | text | 被邀请邮箱 |
| role | text | `editor` / `viewer` |
| token_hash | text unique | 邀请链接 token 的 SHA-256 |
| invited_by | uuid fk users null | 邀请人 |
| expires_at | timestamptz | 默认 7 天 |
| accepted_at | timestamptz | 接受时间 |
| created_at | timestamptz | 创建时间 |

唯一键 `(site_id, email)`；重复邀请同一邮箱会刷新 token 与有效期。

### sites

| 列 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid pk | 站点/产品 |
| slug | text unique | `DS_SITE_SLUG`，用于解析 |
| name | text | 站点名 |
| owner_user_id | uuid fk users | 一个用户可以有多个站点 |
| created_at | timestamptz | 创建时间 |

### ai_bindings

| 列 | 类型 | 说明 |
| --- | --- | --- |
| id | uuid pk | 绑定 |
| owner_user_id | uuid fk users null | null = 平台绑定 |
| scope | text | `platform` / `user` |
| name | text | 显示名 |
| provider | text | `new-api`（默认）/ `openai-compatible` / `ollama` |
| auth_type | text | `api_key` / `oauth` |
| base_url | text | 例如 `http://NewAPI:3000/v1` |
| api_key_encrypted | text | AES-256-GCM 密文 |
| key_last4 | text | 末四位，仅用于展示 |
| key_fingerprint | text | SHA-256，用于去重/审计 |
| oauth_account_id | text | OAuth 账号标识（预留） |
| oauth_access_token_encrypted | text | OAuth access token 密文 |
| oauth_refresh_token_encrypted | text | OAuth refresh token 密文 |
| oauth_expires_at | timestamptz | access token 过期时间 |
| oauth_token_type | text | 默认 `Bearer` |
| oauth_scope | text | 授权 scope |
| status | text | `active` / `invalid` / `revoked` |
| last_verified_at | timestamptz | 最近验证时间 |
| created_at / updated_at | timestamptz | 时间戳 |

### site_ai_settings

| 列 | 类型 | 说明 |
| --- | --- | --- |
| site_id | uuid pk fk sites | 一个站点一条设置 |
| binding_id | uuid fk ai_bindings | 站点引用哪个绑定 |
| model | text | 例如 `DeepSeek V4.1Flash` |
| temperature | numeric(3,2) | 默认 0.80 |
| max_tokens | int | 默认 2048 |
| fallback_binding_id | uuid fk ai_bindings null | 备用绑定 |
| quota_mode | text | `key`（模型 Key 余量）/ `account`（账户余额） |
| system_token_encrypted | text | New API 系统访问令牌密文（账户模式） |
| system_token_last4 | text | 系统令牌末四位 |
| new_api_user_id | text | New API 用户 ID（账户模式） |
| oauth_authorize_url | text | OAuth 授权地址 |
| oauth_token_url | text | OAuth 令牌地址 |
| oauth_client_id | text | OAuth Client ID |
| oauth_client_secret_encrypted | text | OAuth Client Secret 密文 |
| oauth_client_secret_last4 | text | Client Secret 末四位 |
| oauth_scopes | text | OAuth scopes，空格分隔 |
| oauth_redirect_url | text | OAuth 回调地址 |
| updated_at | timestamptz | 更新时间 |

### site_identity

| 列 | 类型 | 说明 |
| --- | --- | --- |
| site_id | uuid pk fk sites | 一个站点一条身份配置 |
| identity | jsonb | user / character / welcome |
| updated_at | timestamptz | 更新时间 |

`identity` 是订单内容：使用者、角色名、角色简介、状态、小数据、欢迎语、推荐话题。它由运营在 `/manage` 填写，不由 AI 生成。

### site_layout

| 列 | 类型 | 说明 |
| --- | --- | --- |
| site_id | uuid pk fk sites | 一个站点一条布局 |
| layout | jsonb | `{ tiles: [{ id, size, order, visible }] }` |
| updated_at | timestamptz | 更新时间 |

首页编辑模式保存时写入；公开读取接口是 `/api/v1/site/layout`，管理写入接口是 `/api/v1/admin/layout`。没有配置时前端使用静态默认布局或浏览器本地布局。

### quota_snapshots

| 列 | 类型 | 说明 |
| --- | --- | --- |
| id | bigserial pk | 自增 |
| site_id | uuid fk sites | 站点 |
| source | text | `key` / `account` |
| remaining | double precision | 剩余额度（货币单位） |
| used | double precision | 已用额度 |
| granted | double precision | 总额度 |
| unlimited | boolean | 是否无限额度 |
| currency | text | 默认 `USD` |
| checked_at | timestamptz | 采样时间 |

每次 `/api/v1/admin/quota` 成功查询后追加一条；`/api/v1/admin/quota/history` 按站点读取最近 1–90 天、最多 500 个点，供余量趋势图使用。索引为 `(site_id, checked_at DESC)`。

原始采样保留 30 天，后台每 6 小时清理一次；30 天以上的趋势改用按天聚合。

### quota_daily

| 列 | 类型 | 说明 |
| --- | --- | --- |
| site_id | uuid fk sites | 站点 |
| day | date | UTC 日期 |
| source | text | 当天最后一个样本的 `key` / `account` |
| remaining / used / granted | double precision | 当天最后一个样本的额度 |
| unlimited | boolean | 是否无限额度 |
| currency | text | 默认 `USD` |
| samples | int | 当天采样次数 |
| updated_at | timestamptz | 更新时间 |

主键 `(site_id, day)`。每次追加原始采样时 upsert 当天聚合；`/history?days>30` 从该表读取。

### site_notifications

| 列 | 类型 | 说明 |
| --- | --- | --- |
| site_id | uuid pk fk sites | 一个站点一条通知配置 |
| enabled | boolean | 是否启用低余额通知 |
| low_threshold | double precision | 低余额阈值 |
| cooldown_minutes | int | 两次提醒的最小间隔 |
| webhook_url_encrypted | text | Webhook 地址密文 |
| webhook_last4 | text | Webhook 末四位 |
| webhook_format | text | `generic` / `wecom` / `dingtalk` |
| email_recipients | text | 逗号分隔的收件人 |
| last_alert_at | timestamptz | 上次成功提醒时间，用于冷却 |
| updated_at | timestamptz | 更新时间 |

## 2. 解析顺序

```text
请求站点 slug
  → site_ai_settings.binding_id
  → 若不存在：平台默认 binding
  → 若仍不存在：返回“未配置”，chat 回退 mock
```

一个用户拥有多个站点时：

- 每个站点有自己的 `site_ai_settings`；
- 同一个 `ai_bindings` 可以被多个站点引用；
- 模型、温度、max_tokens 可以逐站点覆盖；
- 密钥只存一份，轮换后所有引用该 binding 的站点一起生效。

## 3. 密钥与安全

- `api_key_encrypted` 使用 AES-256-GCM（`internal/secrets`）。
- `DS_SECRET_KEY` 需要是 **base64 编码的 32 字节密钥**：

```bash
openssl rand -base64 32
```

- 开发环境未配置时使用临时密钥并打 warning：配置可保存，但重启后旧密文无法解密。
- `key_last4` 与 `key_fingerprint` 用于 UI 展示和审计；完整 Key 永不出接口。
- `ai_bindings.owner_user_id` 为 null 表示平台默认绑定；用户绑定后续通过 `/me/ai-bindings` 写入。
- OAuth 字段已预留，先支持 `auth_type=api_key`。

## 4. 管理 API 与写入路径

```text
template /manage
  → PUT /api/v1/admin/ai-settings
  → settings.Service.Save
  → secrets.Cipher.Encrypt
  → PostgresStore.Save
       upsert sites
       insert/update ai_bindings
       upsert site_ai_settings

template /manage · 订单身份
  → PUT /api/v1/admin/identity
  → identity.Service.Save
  → PostgresStore.Save
       upsert sites
       upsert site_identity

template 首页 · 编辑布局
  → PUT /api/v1/admin/layout
  → layout.Service.Save
  → PostgresStore.Save
       upsert sites
       upsert site_layout
```

当前 `PostgresStore.Save` 是**站点级平台 binding**：每个站点一条 binding。后续用户自助绑定会扩展为：

- 一个用户多条 `ai_bindings`；
- 站点从自己的 binding 列表中选择；
- 平台默认 binding 只作为兜底。

## 5. 与聊天链路的关系

```text
POST /api/v1/chat/stream
  → settings.Service.Resolve(site)
  → decrypt api_key
  → ai.NewChatProvider(provider, baseUrl, apiKey, model)
  → New API / OpenAI-compatible SSE
```

因此管理页保存后，**下一次对话立即生效**，无需重启 API。

## 6. 完整规划中的表

这些还没有建，按 Phase 1 逐步补：

| 域 | 表 |
| --- | --- |
| 订单 | `orders`、`order_items`、`module_entitlements` |
| 角色 | `characters`、`lore_entries` |
| 对话 | `conversations`、`messages` |
| 记忆 | `memory_facts`、`memory_summaries`、`memory_embeddings` |
| Feed | `feed_sources`、`feed_items`、`feed_reads` |
| 模块 | `module_records` |
| 素材 | `assets` |
| 运营 | `usage_events`、`notifications`、`audit_logs`、`consents`、`deletion_requests` |

约定：

- 所有业务表带 `site_id`；一个用户可有多个 `sites`。
- 主键 UUID；时间 `timestamptz`；软删除 `deleted_at`。
- `memory_embeddings.embedding` 使用 `vector(1024)`（bge-m3）。
- 核心模块用专用表，轻量模块用 `module_records` JSONB。
- 当前 schema 由 `schema.sql` 幂等执行；表稳定后切换到 goose 版本化迁移。
- 高隐私订单可单租户独立库；标准订单共享库 + `site_id` 隔离，RLS 可选。

## 7. 当前限制

- 目前真正落地的表是 `users`、`sites`、`ai_bindings`、`site_ai_settings`、`site_identity`、`site_layout`；其他仍是文档设计。
- 没有认证/用户注册；`users` 表是预留。
- 管理 API 用 `DS_ADMIN_TOKEN` 保护，不是完整后台权限系统。
- 用户级多 binding 与 OAuth 尚未实现。
- 没有迁移版本号；后续切 goose。
