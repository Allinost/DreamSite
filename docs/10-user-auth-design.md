# 10 · 用户登录与多站点切换设计

> 状态：MVP 已实现账号密码登录、HttpOnly Cookie 会话、站点列表/新建与 `X-DS-Site` 切换；邮箱验证、找回密码、GitHub/Google OAuth 登录、登录限流、成员邀请与 owner/editor/viewer 权限已接入。公开站点支持 `?site=slug`，自定义域名与 Redis 多实例存储仍待后续。
> 当前实现：`backend/internal/auth`、`backend/internal/platform`、`/api/v1/auth/*`、`/api/v1/me/sites`、`/api/v1/admin/system`、`/login`、`/register`、`/sites`、`/verify-email`、`/forgot-password`、`/reset-password`。

## 1. 范围

### 本期目标

- 用户注册 / 登录 / 退出
- 一个用户拥有多个站点
- 站点切换器与当前站点上下文
- 站点级权限校验，替换 `DS_ADMIN_TOKEN` 单令牌模式
- 会话安全、CSRF 防护、登录限流
- 兼容现有 `sites` / `site_ai_settings` / `site_identity` / `site_layout` / `site_notifications`

### 暂不包含

- 团队协作与成员角色
- 访客注册、公开社区
- 支付、套餐、续费
- 企业 SSO / SCIM
- 自定义域名自动签发

## 2. 角色与权限

| 角色 | 范围 | 能力 |
| --- | --- | --- |
| `owner` | 站点 | 管理站点全部配置、AI 凭证、通知、布局、订单身份 |
| `editor` | 站点 | 编辑内容/布局/Feed，不可查看或轮换 AI 密钥 |
| `viewer` | 站点 | 只读查看用量与配置摘要 |
| `platform_admin` | 平台 | 运营后台，可代管站点（需审计） |

第一期只实现 `owner`。表结构预留 `site_members`，后续加 `editor` / `viewer`。

## 3. 登录方式

### 3.1 邮箱 + 密码

- 注册：邮箱 + 密码 + 显示名。
- 密码使用 Argon2id（推荐）或 bcrypt cost ≥ 12。
- 邮箱验证：注册后发送一次性验证链接，未验证账号只能登录不能发布。
- 找回密码：一次性 token，30 分钟过期，使用后失效。

### 3.2 邮箱魔法链接

- 输入邮箱，发送 15 分钟有效的一次性链接。
- 适合不想记密码的用户；与密码登录共用 `users`。
- 魔法链接 token 只存哈希，使用后立即删除。

### 3.3 OAuth 登录

- GitHub / Google / 微信开放平台按需接入。
- 与 AI 供应商 OAuth 分开：这里是 DreamSite 用户身份，不是 New API 账号。
- OAuth 回调后绑定 `user_oauth_accounts(provider, provider_account_id)`。
- 同一邮箱已存在时，要求先登录原账号再绑定，避免账号合并劫持。

### 3.4 访客

- 站点可配置 `visibility: public | unlisted | private`。
- 私密站点只允许站点成员访问，访客需要邀请链接。
- 访客不进入管理后台，只读首页/模块。

## 4. 会话设计

### 4.1 Cookie 会话

推荐服务端会话 + HttpOnly Cookie，而不是把 JWT 放 localStorage。

```text
Set-Cookie: ds_session=<opaque-token>;
  HttpOnly; Secure; SameSite=Lax; Path=/; Max-Age=2592000
```

- 数据库只存 token 的 SHA-256 哈希。
- 会话默认 30 天，滑动续期；修改密码/退出全部设备时撤销。
- 生产环境必须 `Secure`；本地开发允许 `http://localhost`。
- 前端不读取会话 token，避免 XSS 直接窃取。

### 4.2 CSRF

- 写请求要求 `Origin` / `Referer` 校验。
- 或使用 double-submit cookie：`ds_csrf` 可读 Cookie + `X-CSRF-Token` 请求头。
- 登录、注册、找回密码接口做 IP + 邮箱双维度限流。

### 4.3 管理 API 迁移

当前：

```text
X-Admin-Token: DS_ADMIN_TOKEN
```

目标：

```text
Cookie: ds_session=...
X-DS-Site: <site-slug>
```

中间件解析会话 → 加载用户 → 校验 `site_members` 权限 → 注入 `site_id` / `role`。

`DS_ADMIN_TOKEN` 保留为平台运营应急通道，默认关闭，使用时记录审计日志。

## 5. 数据模型

```sql
CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text UNIQUE NOT NULL,
    password_hash text NOT NULL DEFAULT '',
    display_name text NOT NULL DEFAULT '',
    email_verified_at timestamptz,
    status text NOT NULL DEFAULT 'active',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE user_sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash text UNIQUE NOT NULL,
    user_agent text NOT NULL DEFAULT '',
    ip text NOT NULL DEFAULT '',
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE site_members (
    site_id uuid NOT NULL REFERENCES sites (id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role text NOT NULL DEFAULT 'owner' CHECK (role IN ('owner', 'editor', 'viewer')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (site_id, user_id)
);

CREATE TABLE user_oauth_accounts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    provider text NOT NULL,
    provider_account_id text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (provider, provider_account_id)
);

CREATE TABLE auth_tokens (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind text NOT NULL, -- verify_email | reset_password | magic_link
    token_hash text UNIQUE NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
```

现有 `users` 表需要补 `password_hash`、`email_verified_at`、`status`、`updated_at`；`sites.owner_user_id` 继续保留，作为主 owner 的冗余字段。

## 6. API 设计

```text
POST   /api/v1/auth/register
POST   /api/v1/auth/login
POST   /api/v1/auth/logout
GET    /api/v1/auth/session
POST   /api/v1/auth/verify-email
POST   /api/v1/auth/forgot-password
POST   /api/v1/auth/reset-password
POST   /api/v1/auth/magic-link
GET    /api/v1/auth/magic-link/callback

GET    /api/v1/me
PATCH  /api/v1/me
GET    /api/v1/me/sites
POST   /api/v1/me/sites
PATCH  /api/v1/me/sites/{id}
DELETE /api/v1/me/sites/{id}

GET    /api/v1/auth/oauth/{provider}/start
GET    /api/v1/auth/oauth/{provider}/callback
POST   /api/v1/me/oauth/{provider}/unlink
```

站点级管理接口保持现有路径，只把鉴权从 `X-Admin-Token` 换成会话 + `X-DS-Site`：

```text
GET/PUT /api/v1/admin/ai-settings
GET/PUT /api/v1/admin/identity
GET/PUT /api/v1/admin/layout
GET     /api/v1/admin/quota
GET/PUT /api/v1/admin/notifications
```

## 7. 前端改造

### 7.1 路由

```text
/login
/register
/verify-email
/forgot-password
/reset-password
/account               账号设置
/account/sites         站点列表
/sites/new             新建站点
/:siteSlug/manage      站点管理
```

当前 `/manage` 可以保留为“当前站点管理”的兼容入口。

### 7.2 站点上下文

- 登录后请求 `/api/v1/me/sites`。
- 当前站点存 URL 或 `localStorage`，不要只存全局变量。
- 所有管理请求带 `X-DS-Site`。
- 切换站点时重新加载站点配置、身份、布局、通知与余量。
- 顶部站点切换器显示站点名 + 角色；无站点时引导创建。

### 7.3 权限态

- `owner`：完整管理页。
- `editor`：隐藏 AI Key、系统令牌、通知密钥。
- `viewer`：只读，隐藏保存按钮。
- 未登录访问管理页 → 跳转 `/login?next=...`。

## 8. 兼容与迁移

1. 新增表与字段，不删除现有 `owner_user_id`。
2. 为现有站点创建一个平台 owner 用户，或保持 `owner_user_id` 为空。
3. 管理 API 双栈一段时间：
   - 有会话 → 走会话权限。
   - 无会话但 `DS_ADMIN_TOKEN` 正确 → 允许平台运营访问，并记录审计。
4. 前端逐步从 `sessionStorage.dreamsite.adminToken` 迁移到 Cookie 会话。
5. 迁移完成后关闭 `DS_ADMIN_TOKEN` 写权限，仅保留只读应急。

## 9. 安全清单

- [ ] 密码 Argon2id / bcrypt，禁止明文或可逆存储
- [ ] 登录失败限流与指数退避
- [ ] 会话 token 哈希存储、HttpOnly、Secure、SameSite
- [ ] CSRF 防护
- [ ] 邮箱验证与找回密码 token 单次使用
- [ ] OAuth state + PKCE（支持时）
- [ ] 站点权限每次请求校验，不能只靠前端隐藏
- [ ] 管理操作审计日志
- [ ] 敏感字段加密（AI Key、OAuth token、Webhook、SMTP 密码）
- [ ] 退出全部设备 / 修改密码撤销会话
- [ ] 备份与恢复演练

## 10. 分阶段落地

### Phase A · 账号与会话

- `users` 扩展、`user_sessions`
- 注册/登录/退出/会话查询
- 邮箱验证、找回密码
- `/login`、`/register`、`/account`

### Phase B · 多站点

- `site_members`
- `/api/v1/me/sites`
- 站点切换器与 `X-DS-Site`
- 管理 API 会话鉴权

### Phase C · OAuth 登录

- GitHub / Google 登录
- 账号绑定/解绑
- 同邮箱合并保护

### Phase D · 权限细化

- `editor` / `viewer`
- 邀请成员
- 审计日志与运营代管

## 11. 待确认

1. 首发登录方式：邮箱密码、魔法链接，还是只做 OAuth？
2. 是否允许公开注册，还是邀请制/运营开号？
3. 站点 slug 是否允许用户修改？修改后旧链接如何跳转？
4. 一个用户默认站点数量上限与套餐边界。
5. 是否需要中国大陆手机号/微信登录。
6. 运营代管是否需要双人确认。
