# Backend · Go API

Phase 0 的 Go 服务骨架：标准库 `net/http` + chi 路由、结构化日志、CORS、站点配置与 mock SSE 对话流。

AI 能力全部走外部服务/容器：默认 **New API**（OpenAI-compatible）负责对话，Ollama `bge-m3`（567M，1024 维）负责 Embedding；ComfyUI（图像）与 TTS/ASR/重排/OCR 暂缓接入。Go 直接通过 HTTP/SSE/WebSocket 调用，不引入 Python 业务后端。

## 目录

```text
backend/
├─ cmd/api/                  # API 入口
├─ internal/
│  ├─ ai/                    # New API/OpenAI-compatible chat、Ollama embedding、ComfyUI client
│  ├─ app/                   # 路由与中间件
│  ├─ chat/                  # 对话 SSE（当前为 mock）
│  ├─ config/                # 环境变量
│  ├─ httpx/                 # JSON/错误响应
│  ├─ secrets/               # AES-256-GCM 凭证加密
│  └─ site/                  # 站点信息与配置
├─ deployments/              # 本地依赖 compose
├─ go.mod
└─ go.sum
```

## 运行

```bash
# 可选：启动 Postgres / Redis / MinIO（Phase 1 开始使用）
docker compose -f backend/deployments/docker-compose.dev.yml up -d

# 启动 API
npm run api
# 或
cd backend && go run ./cmd/api
```

默认监听 `:8080`。Go 进程不自动读取 `.env`：本地运行请设置环境变量，生产由 compose 注入。

## 1Panel / New API 容器网络

生产 compose 已按 `1panel-network` 外部网络配置：

```bash
# 确保 New API 容器已加入 1panel-network，容器名为 NewAPI，端口 3000
docker compose -f backend/deployments/docker-compose.yml up -d --build
```

默认环境：

```text
AI_PROVIDER=new-api
AI_BASE_URL=http://NewAPI:3000/v1
AI_MODEL=DeepSeek V4.1Flash
AI_API_KEY=<平台默认 Key>
```

- 同一网络内用容器名连接，不经过公网域名。
- 如果 New API 容器名/端口不同，改 `AI_BASE_URL` 即可。
- 未设置 `AI_BASE_URL` 时 chat 自动回退 mock，方便本地/演示。
- 设置后 `/api/v1/chat/stream` 会走真实 New API 流式响应。

## 管理功能

前端入口：`/manage`。后端接口：

```bash
curl http://localhost:8080/api/v1/admin/ai-settings \
  -H "X-Admin-Token: dev-admin-token"

curl -X PUT http://localhost:8080/api/v1/admin/ai-settings \
  -H "Content-Type: application/json" \
  -H "X-Admin-Token: dev-admin-token" \
  -d '{"provider":"new-api","baseUrl":"http://NewAPI:3000/v1","model":"DeepSeek V4.1Flash","apiKey":"sk-..."}'

curl -X POST http://localhost:8080/api/v1/admin/ai-settings/test \
  -H "Content-Type: application/json" \
  -H "X-Admin-Token: dev-admin-token" \
  -d '{"baseUrl":"http://NewAPI:3000/v1","apiKey":"sk-..."}'

# 订单身份：使用者 / 角色 / 欢迎语
curl http://localhost:8080/api/v1/admin/identity \
  -H "X-Admin-Token: dev-admin-token"

curl -X PUT http://localhost:8080/api/v1/admin/identity \
  -H "Content-Type: application/json" \
  -H "X-Admin-Token: dev-admin-token" \
  -d '{"user":{"displayName":"兔兔"},"character":{"name":"狗狗女王"},"welcome":{"greeting":"兔兔，你来了。"}}'

# 首页布局：顺序 / 大小 / 显隐
curl -X PUT http://localhost:8080/api/v1/admin/layout \
  -H "Content-Type: application/json" \
  -H "X-Admin-Token: dev-admin-token" \
  -d '{"tiles":[{"id":"chat","size":"lg","order":10,"visible":true}]}'

# API 余量：优先用当前站点绑定的模型 Key 查 /api/usage/token/
curl http://localhost:8080/api/v1/admin/quota \
  -H "X-Admin-Token: dev-admin-token"
```

- 管理令牌：`DS_ADMIN_TOKEN`，开发环境默认 `dev-admin-token`。
- AI 配置存入 `site_ai_settings` + `ai_bindings`；密钥 AES-256-GCM 加密。
- 订单身份存入 `site_identity`（user / character / welcome jsonb）；前端通过 `/api/v1/site/identity` 覆盖静态默认值。
- 首页布局存入 `site_layout`（tiles jsonb）；前端通过 `/api/v1/site/layout` 覆盖默认顺序/大小/显隐。
- API 余量走 New API `/api/usage/token/`（模型 Key）或 `/api/user/self`（系统令牌 + `New-Api-User`，可选）；`/api/status` 的 `quota_per_unit` 用于换算。
- 未配置 `DATABASE_URL` 时使用内存存储，重启丢失。
- 数据库 schema 见 `internal/settings/schema.sql` 与 [docs/09-postgres.md](../docs/09-postgres.md)。

## 接口

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/api/v1/site
curl http://localhost:8080/api/v1/site/config

curl -N -X POST http://localhost:8080/api/v1/chat/stream \
  -H "Content-Type: application/json" \
  -d '{"message":"晚安"}'
```

SSE 事件：

```text
event: meta   data: {"messageId":"...","model":"mock-dream-1"}
event: delta  data: {"text":"晚"}
event: state  data: {"mood":"calm","affection":52}
event: done   data: {"finish":"stop","usage":{"in":120,"out":37}}
```

## 环境变量

见 `.env.example`。当前只读取：

| 变量 | 默认 | 说明 |
| --- | --- | --- |
| `DS_ADDR` | `:8080` | 监听地址 |
| `DS_ENV` | `development` | 环境 |
| `DS_SITE_SLUG` | `hikari-demo` | 默认站点 |
| `DS_ALLOWED_ORIGINS` | `http://localhost:5173,...` | CORS 白名单 |
| `DS_ADMIN_TOKEN` | 开发默认 `dev-admin-token` | `/manage` 与管理 API 令牌 |
| `DATABASE_URL` | 空 | 配置 PostgreSQL；为空时退化为内存 |
| `DS_SECRET_KEY` | 空 | base64 32 字节，用于加密 AI Key |

AI 相关配置已在 `.env.example` 预留，但当前 API 进程尚未读取/接线：

| 变量 | 说明 |
| --- | --- |
| `AI_PROVIDER` | `new-api`（默认）/ `openai-compatible` / `ollama` |
| `AI_BASE_URL` | 供应商地址（New API 需带 `/v1`） |
| `AI_API_KEY` | 平台默认 Key；用户绑定后使用加密存储的 Key |
| `AI_MODEL` | 默认模型 |
| `OLLAMA_BASE_URL` | Ollama 地址 |
| `OLLAMA_EMBED_MODEL` | `bge-m3` |
| `EMBEDDING_DIM` | `1024` |

## 当前限制

- 未配置 `AI_BASE_URL` 时对话走 mock；配置后走 New API/兼容 provider。真实系统提示词、记忆与落库还没接。
- New API 的用户绑定、加密存储、站点引用尚未实现；当前只有平台默认 Key（环境变量）。
- 订单身份与首页布局已可管理，但共用 `DS_ADMIN_TOKEN`，不是完整账号权限。
- OAuth 账号授权尚未实现，先支持 API Key。
- ComfyUI 与 TTS 暂缓。
- 没有数据库、迁移、认证、限流与审核。
- 站点配置是硬编码 demo，尚未读取 `business/orders`。
- 没有 OpenAPI 生成与前端客户端。

## 下一步

1. 加 `ai_bindings` / `site_ai_settings`：New API 用户绑定（先 API Key）、加密、验证、站点引用。
2. 把角色卡/记忆接进 chat handler：系统提示词、上下文、流式落库。
3. 加 Postgres + goose 迁移 + 会话/消息/角色表。
4. 后续：New API OAuth 账号授权。
3. 加站点解析中间件、认证与配额。
4. 加 Feed 抓取 worker（RSS/RSSHub）。
5. 生成 OpenAPI 与前端类型客户端。
