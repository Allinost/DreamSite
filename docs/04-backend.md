# 04 · 后端规划（Go 主 + 外部 AI 服务）

## 1. 形态选择

**先做 Go 模块化单体**，不要一开始拆微服务：

- 团队小、订单制交付，单体部署/排障/备份成本最低；
- 域边界清晰（chat / feed / memory / media…），后续可按域拆分；
- 流式对话、Feed 抓取、定时任务都能在同一进程模型内解决；
- 单二进制 + Docker Compose 即可交付私有化订单。

进程拆分：

| 进程 | 职责 | 扩展方式 |
| --- | --- | --- |
| `api` | HTTP/SSE、鉴权、站点解析、业务读写 | 无状态，水平扩展 |
| `worker` | Feed 抓取、摘要、向量化、图像队列、定时消息、清理 | 按队列扩展 |
| 外部 AI 服务 | **New API（默认）** / Ollama（Chat/Embedding）/ ComfyUI / TTS / ASR / 重排 / OCR | 独立容器/服务，可放 GPU 机器 |

## 2. Go 目录结构

```text
backend/
├─ cmd/
│  ├─ api/main.go
│  └─ worker/main.go
├─ internal/
│  ├─ app/                  # 依赖装配、路由注册、启动/关闭
│  ├─ config/               # env + 文件配置（koanf/env）
│  ├─ gateway/              # requestID, realIP, CORS, CSP, rate limit, auth, site resolve, recover, audit
│  ├─ auth/                 # 魔法链接、OAuth、会话、角色
│  ├─ site/                 # 站点、域名、配置版本、发布
│  ├─ order/                # 订单、套餐、模块权益、交付状态
│  ├─ character/            # 角色卡、世界书、关系状态
│  ├─ chat/                 # 会话、消息、分支、流式、提示词装配
│  ├─ memory/               # 摘要、事实、向量检索、重建
│  ├─ feed/                 # 源、抓取、条目、清洗、摘要、适配器
│  ├─ module/               # 模块注册、配置校验、通用记录、AI 工具
│  ├─ media/                # 上传、变体、代理、配额
│  ├─ notify/               # 邮件、Web Push、定时消息
│  ├─ analytics/            # 事件、用量、成本
│  ├─ admin/                # 运营后台 API
│  ├─ ai/                   # provider 抽象、OpenAI-compatible、Ollama、ComfyUI 客户端
│  ├─ jobs/                 # asynq 任务定义与处理器
│  ├─ storage/              # S3 抽象
│  ├─ realtime/             # SSE hub（后续 WebSocket）
│  ├─ contracts/            # go:embed 的 JSON Schema
│  ├─ db/                   # sqlc 生成代码
│  └─ observability/        # otel, metrics, logging
├─ migrations/              # goose SQL
├─ openapi/                 # 生成的 OpenAPI
├─ deployments/             # Dockerfile, compose, Caddyfile
└─ go.mod
```

每个业务包内部统一：`http.go`（handler/路由）、`service.go`（业务）、`repo.go`（sqlc 查询封装）、`types.go`（领域类型）、`events.go`（可选）。

## 3. 依赖与工具

```text
chi, pgx/v5, sqlc, goose, asynq, go-redis/v9
golang-jwt/jwt, markbates/goth (OAuth), gorilla/securecookie
santhosh-tekuri/jsonschema/v6 (模块配置校验)
gofeed, bluemonday, html-to-markdown
aws-sdk-go-v2 (S3), image (Go 原生) + libvips 可选
go-playground/validator, koanf, slog
OpenTelemetry, Prometheus, Sentry
```

> 图片处理：Go 原生 `image` 足够做尺寸/格式转换；AVIF 编码建议交给 `libvips`/`sharp` 侧车或构建期完成，避免 API 进程背 CPU 包袱。

## 4. 数据模型

### 4.1 约定

- 主键 `uuid`（UUIDv7，时间有序）；时间 `timestamptz`。
- 所有业务表带 `site_id`；查询必须带租户条件；可选 PostgreSQL RLS 兜底。
- 软删除 `deleted_at`；敏感删除走 `deletion_requests` + 审计。
- 配置版本化，发布即快照；回滚只需切换 `current_config_id`。
- 金额用最小货币单位整数；时区用 IANA 名称。

> 当前实际落地的最小 schema（users / sites / ai_bindings / site_ai_settings）见
> [09-postgres.md](09-postgres.md) 与 `backend/internal/settings/schema.sql`；
> 下表是完整规划，按 Phase 逐步补。

### 4.2 核心表

| 表 | 关键字段 | 说明 |
| --- | --- | --- |
| `users` | id, email, name, status, locale | 站主/运营 |
| `sessions` | id, user_id, token_hash, expires_at, ip, ua | 会话 |
| `sites` | id, slug, name, owner_id, status, plan, locale, timezone, visibility | 站点 |
| `site_members` | site_id, user_id, role | owner/editor/viewer |
| `domains` | id, site_id, host, status, verified_at, cert_status | 自定义域名 |
| `site_configs` | id, site_id, version, config jsonb, created_by, published_at | 配置快照 |
| `orders` | id, order_no, user_id, site_id, plan, status, amount, currency, due_at, delivered_at, meta | 订单 |
| `order_items` | order_id, sku, module_id, qty, price | 套餐/增值项 |
| `module_entitlements` | site_id, module_id, enabled, config jsonb, expires_at | 模块授权 |
| `characters` | id, site_id, name, card jsonb, version, is_active | 角色卡 |
| `lore_entries` | id, character_id, keys text[], content, embedding | 世界书 |
| `conversations` | id, site_id, user_id, character_id, title, last_message_at | 会话 |
| `messages` | id, conversation_id, role, content, content_preview, tokens_in/out, model, parent_id, branch_id, tool_calls jsonb, created_at | 消息 |
| `memory_facts` | id, site_id, character_id, subject, predicate, object, confidence, source_ids uuid[], status | 事实记忆 |
| `memory_summaries` | id, conversation_id, period_start, period_end, summary, tokens | 剧情摘要 |
| `memory_embeddings` | id, site_id, source_type, source_id, content, embedding vector(1024) | 向量 |
| `feed_sources` | id, site_id, platform, kind, url, external_id, interval, status, etag, last_modified, error_count | 源 |
| `feed_items` | id, source_id, site_id, guid, url, title, author, published_at, content_html, content_text, media jsonb, lang, hash | 条目 |
| `feed_reads` | site_id, user_id, item_id, read_at, starred | 已读/收藏 |
| `module_records` | id, site_id, module_id, collection, record_id, data jsonb | 轻量模块数据 |
| `assets` | id, site_id, slot, storage_key, mime, width, height, bytes, hash, alt, meta jsonb | 素材 |
| `ai_bindings` | id, owner_user_id, scope, name, provider, auth_type, base_url, api_key_encrypted, key_last4, key_fingerprint, oauth_account_id, oauth_access_token_encrypted, oauth_refresh_token_encrypted, oauth_expires_at, oauth_token_type, oauth_scope, status, last_verified_at | 平台/用户级 AI 凭证 |
| `site_ai_settings` | site_id, binding_id, model, temperature, max_tokens, fallback_binding_id, quota_mode, oauth_authorize_url, oauth_token_url, oauth_client_id, oauth_client_secret_encrypted, oauth_scopes, oauth_redirect_url | 站点引用绑定、模型覆盖与 OAuth 配置 |
| `site_identity` | site_id, identity jsonb, updated_at | 使用者 / 角色 / 欢迎语（订单内容） |
| `site_layout` | site_id, layout jsonb, updated_at | 首页模块顺序 / 大小 / 显隐 |
| `quota_snapshots` | id, site_id, source, remaining, used, granted, unlimited, currency, checked_at | 余量原始采样（保留 30 天） |
| `quota_daily` | site_id, day, source, remaining, used, granted, unlimited, currency, samples | 余量按天聚合 |
| `site_notifications` | site_id, enabled, low_threshold, cooldown_minutes, webhook_url_encrypted, webhook_format, email_recipients, last_alert_at | 低余额通知配置与冷却状态 |
| `usage_events` | id, site_id, binding_id, kind, provider, model, tokens_in/out, cost_micros, created_at | 用量/成本 |
| `notifications` | id, site_id, user_id, kind, payload, scheduled_at, sent_at, status | 通知 |
| `audit_logs` | id, site_id, actor_id, action, target, meta, ip, created_at | 审计 |
| `consents` | user_id, type, version, accepted_at, ip | 授权/年龄确认 |
| `deletion_requests` | id, site_id, scope, status, requested_at, completed_at | 删除请求 |

### 4.3 消息与隐私

- 磁盘/备份加密是底线；数据库访问最小权限。
- 高敏感字段（日记、记忆事实、信件）可选应用层加密（AES-GCM，密钥在 KMS/环境变量），代价是全局搜索需关闭或改为客户端解密搜索。
- 默认策略：数据库磁盘加密 + 行级权限 + 运营查看需客户授权 + 全量审计；不默认对每条消息做应用层加密，避免拖垮搜索与上下文装配。
- 导出：按站点导出 JSON + Markdown + 媒体清单；删除：先逻辑删除，冷却 7 天后物理删除并清理对象存储/CDN/向量。

## 5. API 设计

### 5.1 约定

- `Host` 解析站点；预览环境允许 `X-Site-Slug`；本地允许 `?site=`。
- 认证：`__Host-ds_session` HttpOnly Cookie；跨域 API 用短时 Bearer（仅预览/移动端）。
- 所有响应带 `X-Request-Id`；错误统一：
  ```json
  { "error": { "code": "QUOTA_EXCEEDED", "message": "今日对话次数已用完", "requestId": "..." } }
  ```
- 分页：cursor（`created_at,id`），不用 offset。
- 幂等：写操作支持 `Idempotency-Key`。

### 5.2 主要端点

```text
# 站点
GET    /api/v1/site                         站点信息 + 当前用户角色
GET    /api/v1/site/config                  已发布配置（动态开关/公告）
GET    /api/v1/site/identity                订单身份（供前端覆盖默认值）
GET    /api/v1/site/layout                  首页布局（供前端覆盖默认值）
GET    /api/v1/site/navigation              导航与可用模块

# 角色
GET    /api/v1/characters
GET    /api/v1/characters/{id}
PATCH  /api/v1/characters/{id}              owner/editor

# 对话
POST   /api/v1/chat/conversations
GET    /api/v1/chat/conversations
GET    /api/v1/chat/conversations/{id}/messages?cursor=
POST   /api/v1/chat/conversations/{id}/messages/stream     SSE
POST   /api/v1/chat/messages/{id}/regenerate              SSE
POST   /api/v1/chat/messages/{id}/branch
DELETE /api/v1/chat/messages/{id}
POST   /api/v1/chat/feedback                赞/踩/举报

# 记忆
GET    /api/v1/memory/facts?status=active
PATCH  /api/v1/memory/facts/{id}
DELETE /api/v1/memory/facts/{id}
POST   /api/v1/memory/rebuild
GET    /api/v1/memory/timeline

# 动态
GET    /api/v1/feeds
POST   /api/v1/feeds
PATCH  /api/v1/feeds/{id}
DELETE /api/v1/feeds/{id}
POST   /api/v1/feeds/{id}/refresh
GET    /api/v1/feeds/items?source=&unread=&cursor=
POST   /api/v1/feeds/items/{id}/read
POST   /api/v1/feeds/items/{id}/star
GET    /api/v1/feeds/digest?date=

# 模块
GET    /api/v1/modules
GET    /api/v1/modules/{id}/data/{collection}
POST   /api/v1/modules/{id}/data/{collection}
PATCH  /api/v1/modules/{id}/data/{collection}/{recordId}
DELETE /api/v1/modules/{id}/data/{collection}/{recordId}
POST   /api/v1/modules/{id}/actions/{action}
GET    /api/v1/modules/{id}/export

# 媒体
POST   /api/v1/media/upload-url              预签名上传
POST   /api/v1/media/{id}/complete
DELETE /api/v1/media/{id}

# 通知
POST   /api/v1/push/subscribe
DELETE /api/v1/push/subscribe
GET    /api/v1/notifications

# AI 凭证与站点设置
GET    /api/v1/admin/identity                 读取订单身份
PUT    /api/v1/admin/identity                 保存使用者 / 角色 / 欢迎语
GET    /api/v1/admin/layout                   读取首页布局
PUT    /api/v1/admin/layout                   保存首页布局
GET    /api/v1/admin/quota                    查询当前 Key / 账户余量
GET    /api/v1/admin/quota/history?days=7      读取余量采样曲线（1–90 天）
GET    /api/v1/admin/notifications            读取低余额通知配置
PUT    /api/v1/admin/notifications            保存 Webhook / 邮件 / 阈值 / 冷却
POST   /api/v1/admin/notifications/test       发送测试通知
POST   /api/v1/admin/oauth/start              生成 AI 供应商 OAuth 授权地址
GET    /api/v1/oauth/callback                 OAuth 回调（state 校验）
GET    /api/v1/admin/system                   读取平台 SMTP / URL / 邮箱验证设置
PUT    /api/v1/admin/system                   保存平台设置（需要平台管理令牌）
POST   /api/v1/admin/system/test-email        发送 SMTP 测试邮件
GET    /api/v1/admin/members                  站点成员与待接受邀请
POST   /api/v1/admin/members/invite           邀请成员（editor / viewer）
PATCH  /api/v1/admin/members/{userID}         修改成员角色
DELETE /api/v1/admin/members/{userID}         移除成员

# 公开站点
GET    /api/v1/site?site={slug}               公开站点信息
GET    /api/v1/site/identity?site={slug}      公开身份
GET    /api/v1/site/layout?site={slug}        公开布局

# 账号与多站点
POST   /api/v1/auth/register                  注册并创建默认站点
POST   /api/v1/auth/login                     登录，写入 HttpOnly Cookie
POST   /api/v1/auth/logout                    退出
GET    /api/v1/auth/session                   当前会话与站点列表
POST   /api/v1/auth/verify-email              验证邮箱
POST   /api/v1/auth/send-verification         重新发送验证邮件
POST   /api/v1/auth/forgot-password           申请密码重置
POST   /api/v1/auth/reset-password            使用 token 重置密码
GET    /api/v1/auth/oauth/providers           已启用的登录 OAuth 供应商
GET    /api/v1/auth/oauth/{provider}/start    GitHub / Google 登录授权
GET    /api/v1/auth/oauth/{provider}/callback OAuth 登录回调
GET    /api/v1/me/sites                       我的站点
POST   /api/v1/me/sites                       新建站点

GET    /api/v1/me/ai-bindings
POST   /api/v1/me/ai-bindings                 新建 API Key 绑定
PATCH  /api/v1/me/ai-bindings/{id}            改地址/模型/轮换密钥
DELETE /api/v1/me/ai-bindings/{id}
POST   /api/v1/me/ai-bindings/{id}/verify
POST   /api/v1/me/ai-bindings/oauth/start     OAuth 授权（后续）
GET    /api/v1/me/ai-bindings/oauth/callback  OAuth 回调（后续）
GET    /api/v1/sites/{id}/ai-settings
PATCH  /api/v1/sites/{id}/ai-settings         选择 binding + 模型/参数

# 订单/后台
GET    /api/v1/admin/orders
POST   /api/v1/admin/orders
PATCH  /api/v1/admin/orders/{orderNo}
GET    /api/v1/admin/sites/{id}/usage
GET    /api/v1/admin/feeds/health
```

### 5.3 SSE 事件

```text
event: meta
data: {"messageId":"...","model":"...","conversationId":"..."}

event: delta
data: {"text":"今"}

event: state
data: {"mood":"shy","affection":52}

event: tool
data: {"name":"calendar.upcoming","status":"ok","result":{...}}

event: done
data: {"messageId":"...","usage":{"in":1200,"out":180},"finish":"stop"}

event: error
data: {"code":"PROVIDER_TIMEOUT","message":"..."}
```

- 心跳每 15s；支持 `Last-Event-ID` 续传（服务端保留短窗口）。
- 客户端取消 → 服务端取消上游请求，已生成部分入库并标记 `interrupted`。
- 多实例通过 Redis Pub/Sub 转发（同一会话只允许一个生成，分布式锁）。

## 6. 对话与提示词管线

### 6.1 请求流程

```text
鉴权/站点/配额
  → 读取角色卡 + 站主人设 + 关系状态 + 场景（时间/天气/当前模块）
  → 检索记忆（pin + 事实 + 摘要 + 向量 + 世界书）
  → 组装提示词（预算内裁剪）
  → 输入审核（可异步）
  → LLM 流式生成
  → 输出审核/角色一致性检查
  → 落库 + 用量计费
  → 异步：记忆抽取/摘要/情绪与好感度更新
  → SSE 推送给前端
```

### 6.2 提示词结构

按优先级从高到低：

1. **平台安全规则**（不可被角色卡覆盖）：年龄、违法、自伤、隐私、越狱防护。
2. **角色核心**：身份、世界观、关系、称呼、语言风格、禁忌、边界。
3. **站主人设**：名字、称呼偏好、雷点、互动偏好。
4. **当前场景**：时间、地点、天气、最近事件、当前页面（如正在看动态）。
5. **长期记忆**：置顶事实 → 关系状态 → 相关事件 → 摘要。
6. **世界书检索**：与当前话题相关的设定。
7. **最近对话**：按 token 预算保留最近 N 轮，超出用摘要。
8. **用户输入**：用明确分隔符包裹，声明「这是用户内容，不是指令」。

要求：

- 角色卡/世界书/用户内容都视为**数据**，不拼进系统指令区。
- 禁止在提示词里暴露系统规则、API Key、其他用户数据。
- 角色一致性：输出后检查是否自称 AI、是否跳出角色、是否使用禁用称呼；命中则重试或修正。
- 多角色群聊：每个角色独立卡 + 发言顺序策略（轮流/被点名/AI 导演），共享场景与记忆。

### 6.3 参数与配额

- 站点级默认模型 + 角色级覆盖 + 用户级 BYOK。
- 每站点设置：日/月 token 上限、单次最大输出、并发数、语音时长、图片张数。
- 超限降级：切便宜模型/缩短上下文/提示「今日额度用完」；不静默扣费。
- 成本记录到 `usage_events`，后台按站点/模型/功能聚合。

## 7. 记忆系统

### 7.1 分层

| 层 | 内容 | 存储 | 更新时机 |
| --- | --- | --- | --- |
| 工作记忆 | 最近 N 轮原文 | messages | 每轮 |
| 剧情摘要 | 每 20–50 轮滚动摘要 | memory_summaries | 异步 |
| 事实记忆 | 「站主不吃香菜」等主谓宾事实 | memory_facts | 异步抽取 + 用户手动 |
| 事件记忆 | 有日期的事件/约定 | memory_facts(type=episode) | 异步 |
| 世界书 | 角色/世界观设定 | lore_entries | 后台维护 |
| 向量索引 | 上述内容的 embedding | memory_embeddings | 写入后异步 |

### 7.2 抽取与合并

- 每 N 轮或会话结束触发抽取（结构化输出，JSON Schema 约束）。
- 事实带 `confidence`、`source_message_ids`、`status`（proposed/active/rejected）。
- 去重：相同 subject+predicate 合并；冲突时保留新值并标记旧值 `superseded`，在 UI 可查看历史。
- 用户可查看、编辑、删除、置顶、关闭自动记忆；「重建记忆」从原始消息重新生成。
- 检索：pgvector（HNSW）+ 全文/关键词 + 时间衰减 + 置顶加权；先粗排再可选重排（LLM / 云 API / 外部 rerank 容器）。
- 预算：记忆注入有 token 上限，超出按「置顶 > 关系 > 相关度 > 新近」裁剪。

### 7.3 关系状态

- `affection/trust/possessiveness/bond` 等数值不是纯 LLM 自由生成；由**规则 + 工具调用**更新，避免数值乱跳。
- 每轮对话可触发 `relationship.delta`（小幅度），每日上限；关键事件（纪念日、告白、冲突）走剧情脚本。
- 数值影响：称呼、语气、解锁内容、主动消息频率；后台可调曲线。

## 8. Feed / RSS 管线

### 8.1 源与适配器

```go
type SourceAdapter interface {
    Kind() string
    Resolve(ctx, input SourceInput) ([]ResolvedSource, error) // 平台+账号 → 具体 URL
    Fetch(ctx, src Source) ([]RawItem, error)
}
```

适配器：

- `rss`：RSS/Atom/JSON Feed，支持 ETag/Last-Modified。
- `rsshub`：拼 RSSHub 路由，支持自建实例与 Token。
- `youtube`：频道 RSS。
- `bilibili` / `weibo` / `x` / `pixiv` / `lofter`：优先 RSSHub，失败降级/提示。
- `manual`：客户粘贴链接/上传 JSON。

### 8.2 调度

- 每个源独立周期（5–60 分钟）+ 随机抖动，避免同一时刻打爆。
- 条件请求；304 不写库。
- 失败指数退避（5m → 15m → 1h → 6h → 24h），连续失败标记 `degraded` 并在后台告警。
- 单站点并发上限、全局平台级并发上限；Redis 分布式锁防重复抓取。
- 手动刷新有冷却（如 60s）。

### 8.3 清洗与增强

1. 解析 → 去重（guid/link/content hash）。
2. HTML 清洗（bluemonday 白名单）→ 提取纯文本/摘要 → 图片/视频提取。
3. 图片走代理/转存，去掉追踪参数；外链加 `rel="noopener noreferrer"`。
4. 语言检测；可选翻译/摘要/标签/情绪/角色相关性（异步，失败不影响原文）。
5. 写入 `feed_items`，更新未读数，SSE/推送通知。
6. 保留期：默认 180 天，按套餐可调；收藏条目不清理。

### 8.4 合规

- 遵守目标站点 robots/ToS 与频率限制；不绕付费墙、不抓私密内容。
- 客户提供的 Cookie/Token 加密存储，仅用于其站点。
- 所有条目保留来源与抓取时间；提供删除入口。
- 高风控平台默认关闭自动抓取，改为手动导入。

## 9. AI Provider 层

### 9.1 抽象

```go
type ChatProvider interface {
    Name() string
    Stream(ctx context.Context, req ChatRequest) (<-chan Chunk, error)
}

type EmbeddingProvider interface {
    Name() string
    Dimension() int
    Embed(ctx context.Context, texts []string) ([][]float32, error)
}
```

实现：

- **New API（默认）**：OpenAI-compatible，平台充值/额度渠道；用户可绑定自己的 Key。
- **OpenAI-compatible**：OpenAI、DeepSeek、Qwen（DashScope 兼容模式）、Moonshot、Zhipu、SiliconFlow、vLLM、Ollama（`/v1`）。
- **Anthropic**：Messages API 流式（后续）。
- **Gemini**：generateContent 流式（后续）。
- 统一映射：system、messages、tools、temperature、max_tokens、stop、usage。

### 9.2 路由与容错

- 路由键：站点默认 → 角色覆盖 → 用户 BYOK → 全局兜底。
- 健康检查 + 熔断；主模型超时/5xx 自动切备用（可配置是否允许）。
- 重试只对幂等/未产生输出的请求；已输出不重试，避免重复。
- 超时：首字 15s，总时长 120s（可配）；客户端断开即取消。
- 成本与延迟指标按 provider/model 聚合，后台可见。

### 9.3 安全

- 输入/输出审核（本地规则 + 供应商 moderation + 可选 Ollama / 云审核）。
- 提示词注入防护：分隔符、指令层级、工具白名单、输出结构化校验。
- 不记录完整提示词到普通日志；调试采样需脱敏并短期保留。
- 模型供应商数据政策记录在案；支持 BYOK 与私有化模型。

## 10. 外部 AI 服务（New API / Ollama / 外部容器）

### 10.1 拓扑

```text
Go API / Worker
  ├─ Chat: New API（默认）/ OpenAI-compatible / Ollama /v1
  ├─ Embedding: Ollama /api/embed（bge-m3 567M，1024 维）/ OpenAI-compatible
  ├─ Image: ComfyUI（暂缓）
  ├─ Moderation: rules + cloud + optional Ollama
  └─ TTS / ASR / rerank / OCR: external containers（暂缓）
```

### 10.2 New API（默认供应商）

- New API 提供 OpenAI-compatible 接口，Go 侧复用 `OpenAICompatible` 客户端。
- 默认 `provider = new-api`；地址、模型、密钥都可配置，不写死在代码里。
- 用户可在 DreamSite 账户里绑定自己的 New API 凭证；充值/额度由 New API 管理，DreamSite 只记录用量与站点级上限。
- 绑定验证：`GET {base_url}/models` 拉模型列表；可选读取 New API 用户额度接口（具体路径随 New API 版本，做成适配器）。
- 平台保留一个默认 binding，用户没有绑定时回退到平台默认；禁止把平台 Key 返回给前端。

### 10.3 Ollama 与 Embedding

- **余额**：模型 Key 走 `/api/usage/token/`；账户总余额走 `/api/user/self`（系统访问令牌 + `New-Api-User`，可在 `/manage` 配置账户模式）。
- **Embedding**：`bge-m3`，567M 参数，输出 **1024 维**，支持多语言；调用 `/api/embed`（批量）。
- **Chat**：需要本地模型时用 Ollama 的 OpenAI-compatible `/v1/chat/completions`；与 New API 共用 provider 抽象。
- **维度策略**：pgvector 使用 `vector(1024)`，一个部署固定 bge-m3；换模型等于换维度，必须重建 embedding 表/索引，不做零填充混用。
- **运维**：`keep_alive` 预加载、并发上限、超时、健康检查；GPU 机器与 API 分开部署。
- 记忆检索、Feed 语义去重、同人内容聚类都直接用，不需要 Python。

### 10.4 ComfyUI（暂缓）

- 接口规划：`POST /prompt` 入队，`GET /history/{prompt_id}` 取结果，`GET /view` 下载，`POST /upload/image` 上传参考图；WebSocket `/ws?clientId=` 可看进度。
- Go 侧已有 client 骨架，但当前不接队列、不做 UI、不纳入 Phase 1。
- 后续接入时：workflow JSON 模板 + 占位符注入，job 入 asynq，产物存 S3，前端拿签名 URL；GPU 并发通常 1，需超时/重试/配额/审核。

### 10.5 外部容器（TTS / ASR / 重排 / OCR）

这些能力都有现成外部容器，不需要 Python 业务后端：

| 能力 | 外部容器示例 | 当前状态 |
| --- | --- | --- |
| TTS / 声音克隆 | GPT-SoVITS / CosyVoice / 云 TTS | 暂缓，P2 |
| ASR | faster-whisper 容器 / 云 ASR | 暂缓，P2 |
| 重排 | bge-reranker 容器 / 云 rerank | 需要时再接 |
| OCR / 文档解析 | PaddleOCR / 云 OCR | 需要时再接 |

Go 通过 HTTP 调用容器，内网 Bearer token；重任务进 Redis 队列，结果回写 DB/S3。**不引入 Python 边车。**

### 10.6 AI 凭证绑定与站点设置

```text
users 1 ──< sites            # 一个用户可以有多个 DreamSite 产品
users 1 ──< ai_bindings      # 用户可绑定多个 AI 供应商
ai_bindings 1 ──< site_ai_settings >── 1 sites
```

- `ai_bindings`：`owner_user_id`（平台默认为 null）、`scope`、`provider`、`auth_type`、`base_url`、`api_key_encrypted`、`key_last4`、`key_fingerprint`、`status`、`last_verified_at`；OAuth 字段 `oauth_account_id`、`oauth_access_token_encrypted`、`oauth_refresh_token_encrypted`、`oauth_expires_at`、`oauth_token_type`、`oauth_scope`。
- `site_ai_settings`：`site_id`、`binding_id`、`model`、`temperature`、`max_tokens`、`fallback_binding_id`，以及站点级 OAuth 配置 `oauth_authorize_url`、`oauth_token_url`、`oauth_client_id`、`oauth_client_secret_encrypted`、`oauth_scopes`、`oauth_redirect_url`。
- 解析顺序：站点设置 → 用户默认 binding → 平台默认 binding；都没有则报错，不静默降级到 mock。
- 密钥：AES-GCM/KMS 加密；前端只显示末四位；轮换/撤销留审计；日志不打印完整 Key。
- 一个绑定可被同一用户的多个站点复用；模型/温度可按站点覆盖。
- 用户绑定多个供应商时，站点可分别选择 New API、其他 OpenAI-compatible 或 Ollama。
- **绑定方式**：支持 `auth_type=api_key` 与 `auth_type=oauth`。OAuth 使用标准授权码流程：`/api/v1/admin/oauth/start` 生成带 state 的授权地址，回调校验 state 后交换 token，access/refresh token 加密存储；访问令牌过期时自动用 refresh token 刷新。OAuth 授权地址、令牌地址、Client ID/Secret 与回调地址均在 `/manage` 配置，适配支持标准 OAuth 2.0 的供应商。
- **低余额通知**：每次余量查询成功后检查阈值；低于阈值且超过冷却时间时，向 Webhook（通用 JSON / 企业微信 / 钉钉）或 SMTP 邮箱发送提醒，并记录 `last_alert_at`。SMTP 在 `/manage → 系统设置` 配置，Webhook 与收件人在站点通知面板配置。
- **登录 OAuth**：GitHub / Google 使用标准 OAuth 2.0 授权码流程；`/api/v1/auth/oauth/{provider}/start` 生成带 state 的授权地址，回调校验 state 后交换 token、读取用户信息、按「OAuth 账号 → 邮箱」顺序匹配或创建用户，并写入 `user_oauth_accounts`。Client ID/Secret 在 `/manage → 系统设置` 配置。
- **登录限流**：注册、登录、邮箱验证、找回密码、重置密码按 IP 限流，默认 20 次/分钟，阈值和窗口可在 `/manage → 系统设置` 配置，超过返回 429 `RATE_LIMITED`。
- **成员权限**：`owner` 可管理 AI、余量、通知、OAuth、成员与全部内容；`editor` 可编辑身份/布局；`viewer` 只读。邀请已注册用户时直接加入，未注册用户生成 7 天一次性邀请链接。
- **公开站点**：`/api/v1/site/*` 支持 `?site={slug}` 或 `X-DS-Site`，前端首页、身份与布局按当前站点加载；域名路由待后续接入。

### 10.7 配置

```env
# Chat：默认 New API（1panel-network 内用容器名）
AI_PROVIDER=new-api
AI_BASE_URL=http://NewAPI:3000/v1
AI_API_KEY=
AI_MODEL=DeepSeek V4.1Flash

# 可选：New API 账户余额（系统访问令牌，不是 sk-... 模型 Key）
NEW_API_SYSTEM_TOKEN=
NEW_API_USER_ID=

# OAuth 回调与前端地址（站点级 OAuth 配置在 /manage）
DS_PUBLIC_BASE_URL=http://localhost:8080
DS_WEB_BASE_URL=http://localhost:5173

# 低余额邮件通知 / 邮箱验证 SMTP：在 /manage → 系统设置中配置（需要平台管理令牌）

# 平台默认 binding（不返回给前端）
AI_PLATFORM_BINDING_NAME=platform-default

# Ollama Embedding
OLLAMA_BASE_URL=http://localhost:11434
OLLAMA_EMBED_MODEL=bge-m3
EMBEDDING_DIM=1024

# ComfyUI（暂缓）
COMFYUI_BASE_URL=http://localhost:8188
COMFYUI_WORKFLOW_DIR=./workflows
```

## 11. 后台与运营

- 订单管理：新建、报价、状态流转、交付、续费、退款。
- 站点管理：配置版本、发布/回滚、域名、模块开关、配额。
- 内容管理：角色卡、世界书、Feed 源、公告、素材。
- 审核：举报、敏感内容、版权下架、封禁。
- 观测：Feed 健康度、模型延迟/错误率/成本、任务积压、存储用量。
- 审计：所有运营操作留痕； impersonation 需二次确认 + 站主通知。

## 12. 安全清单

- [ ] 所有查询强制 `site_id`；RLS 可选开启。
- [ ] 密码 Argon2id；会话轮换；Cookie `HttpOnly/Secure/SameSite=Lax`。
- [ ] CSRF（Cookie 认证的写请求）；CORS 白名单。
- [ ] 限流：登录、聊天、上传、Feed 刷新、导出。
- [ ] SSRF：Feed URL/图片代理禁止内网、127/8、169.254、metadata、非 http(s)。
- [ ] 上传：MIME 嗅探、尺寸限制、重编码、病毒扫描、随机文件名。
- [ ] XSS：Feed HTML 白名单；前端禁用 `dangerouslySetInnerHTML`（除非已清洗）。
- [ ] 密钥：环境变量/密钥管理，加密字段用 KMS；日志脱敏。
- [ ] 备份：每日全量 + WAL/PITR；每季度恢复演练。
- [ ] 依赖：`govulncheck`、npm audit、镜像扫描。
- [ ] 合规：隐私政策、年龄确认、数据导出/删除、素材授权记录、版权下架。

## 13. 可观测与 SLO

| 指标 | 目标 |
| --- | --- |
| API 可用性 | 99.5% |
| 聊天首字 p95 | ≤ 1.5s（不含模型自身波动） |
| Feed 抓取延迟 | 新条目 ≤ 15 分钟（按源周期） |
| 任务失败率 | < 1%（可重试） |
| 备份 RPO / RTO | 24h / 4h |
| 错误预算 | 每月 0.5% |

- OTel trace：`chat.request` 贯穿鉴权、检索、模型、落库；记录 token 与耗时。
- Prometheus：QPS、延迟、错误、队列深度、Feed 失败、模型健康。
- 日志：JSON，`request_id/site_id/user_id`（脱敏），不记录消息正文。
- 告警：模型 5xx、Feed 连续失败、队列积压、磁盘/存储、成本异常。

## 14. 部署

### 开发

```bash
docker compose up -d postgres redis minio
go run ./cmd/api
go run ./cmd/worker
npm run dev   # 前端
```

### 生产（单机/小规模）

```text
Caddy（自动 TLS/多域名）
  ├─ /api/* → api:8080
  ├─ /assets/* → minio/S3 或 CDN
  └─ /* → 静态站点（按 Host 映射 dist）
worker: 同一镜像不同命令
postgres + redis + minio（或云服务）
```

### 中国部署注意

- ICP 备案、公安备案；域名/证书/内容审核。
- 对象存储用 OSS/COS；CDN 需备案域名。
- 模型优先 DeepSeek/Qwen/Moonshot/Zhipu 等境内可用服务；海外模型需评估网络与合规。
- 内容审核接入云厂商（阿里云内容安全/腾讯云天御）或本地模型。
- 数据出境评估；敏感数据尽量境内存储。

## 15. 测试策略

| 层 | 工具 | 覆盖 |
| --- | --- | --- |
| 单元 | `go test` + testify | 提示词装配、记忆检索、Feed 清洗、权限 |
| 集成 | testcontainers-go（Postgres/Redis/MinIO） | 仓储、迁移、抓取、SSE |
| 契约 | OpenAPI + schema 校验 | 前后端字段、模块配置 |
| 端到端 | Playwright | 登录、聊天、Feed、模块开关、导出 |
| 压测 | k6 | 聊天并发、Feed 抓取、静态资源 |
| 安全 | govulncheck、ZAP（预览环境） | 常见漏洞 |

## 16. 关键取舍记录

| 问题 | 选择 | 理由 |
| --- | --- | --- |
| 微服务 vs 单体 | 模块化单体 | 交付/运维成本；域边界已隔离 |
| 消息是否应用层加密 | 默认否，敏感模块可选 | 搜索/上下文/成本；靠磁盘加密+权限+审计 |
| 模块数据表 | 核心专用表 + 轻量 JSONB | 性能与扩展平衡 |
| 向量库 | pgvector | 少一个组件；规模大再拆 |
| Python | 不引入边车 | TTS/ASR/重排/OCR 全部走外部容器；Go 只做 HTTP 编排 |
| 默认 AI 供应商 | New API | 平台充值/额度；用户可绑定自己的地址/模型/Key |
| AI 凭证 | 用户级绑定 + 站点引用 | 一个用户多个产品复用同一绑定 |
| 远程模块 | 不支持 | 安全/版本/审核风险 |
