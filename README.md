# DreamSite

梦女向 AI 陪伴 + 可插拔模块的定制化站点业务模板。

一句话：为客户交付一个「专属梦向空间」——以梦角身份陪伴的 AI 对话、角色动态聚合、可深度装扮的网页，以及按订单插拔的互动模块。

## 快速开始

```bash
npm install
npm run dev        # 演示站：http://localhost:5173
npm run api        # Go API：http://localhost:8080（可选）
npm run check      # typecheck + lint + test + Go test + build
```

管理入口：`http://localhost:5173/manage`。开发环境会自动创建演示账号 `demo@dreamsite.local` / `dreamsite123`，包含「汪汪狗狗屋」「草莓花园」两个站点；也可以直接注册新账号。生产用 `DS_ADMIN_TOKEN` 作为平台应急通道，普通用户走账号会话。未配置 `DATABASE_URL` 时配置与账号存内存，重启丢失；配置后写入 PostgreSQL。

演示站默认使用前端 mock 对话，不启动 Go API 也能完整浏览。需要真实 SSE 链路时，把 `template/src/site.config.ts` 中 chat 模块的 `transport` 改为 `http`。

## 规划文档

| 文档 | 内容 |
| --- | --- |
| [docs/00-product.md](docs/00-product.md) | 产品定位、用户场景、业务边界、指标与合规 |
| [docs/01-architecture.md](docs/01-architecture.md) | 总体架构、目录结构、技术选型、组合与构建方式 |
| [docs/02-modules.md](docs/02-modules.md) | 模块契约、模块目录（约 70 项）、优先级与 MVP 范围 |
| [docs/03-customization.md](docs/03-customization.md) | 视觉定制体系、素材槽位、主题令牌、素材流水线 |
| [docs/04-backend.md](docs/04-backend.md) | Go 后端、数据模型、AI 对话、记忆、RSS、Python 边车 |
| [docs/05-delivery.md](docs/05-delivery.md) | 订单交付流程、目录规范、CLI、验收与售后 |
| [docs/06-roadmap.md](docs/06-roadmap.md) | 分期路线图、验收标准、风险与排期 |
| [docs/07-decisions.md](docs/07-decisions.md) | 已确认决策与 ADR 记录 |
| [docs/08-implementation.md](docs/08-implementation.md) | 当前实现状态、已知限制与下一步 |
| [docs/09-postgres.md](docs/09-postgres.md) | PostgreSQL 当前实际表、AI 配置写入路径、规划表 |
| [docs/10-user-auth-design.md](docs/10-user-auth-design.md) | 用户登录、会话、多站点切换与权限设计稿 |

## 目录

```text
DreamSite/
├─ frontend/
│  ├─ baseline/          # 模板基座：主题、布局、槽位、模块运行时、配置协议
│  ├─ modules/           # 通用模块：对话、社媒动态、翻页日历、API 余量
│  └─ games/             # 通用游戏：猜拳、击 jio（可全屏）
├─ template/             # 效果演示站（销售与验收用）
├─ business/             # 按订单号区分的定制业务
│  ├─ orders/DS-.../     # 每个订单一个独立目录
│  ├─ templates/order/   # 新建订单模板
│  ├─ scripts/           # 新建、校验、检查订单
│  └─ shared/            # 订单间可复用素材/片段（预留）
├─ backend/              # Go 主后端 + 外部 AI 服务（Ollama / ComfyUI / 模型 API）
├─ scripts/              # 仓库级开发脚本（视觉检查等）
└─ docs/                 # 规划与实现文档
```

## 技术栈

- **前端**：React 19、Vite 8、TypeScript、Tailwind CSS 4、React Router 7、Zod 4。
- **后端**：Go 1.26、chi、结构化日志；默认 AI 供应商为 New API（OpenAI-compatible），可配置地址/模型/密钥；Ollama bge-m3 负责 Embedding；TTS/ASR/重排/OCR 走外部容器。后续 Postgres 17 + pgvector、Redis、S3。不使用 Python 业务后端。
- **包管理**：npm workspaces。
- **代码质量**：Biome、`tsc`、Vite build、Playwright Core 视觉检查。

## 当前状态

Phase 0 骨架已可运行：

- 10 套主题（含奶油橙爪/云朵蓝爪）、模块槽位、错误边界、站点配置 schema。
- 演示站首页、聊天、动态、击 jio、翻页日历、主题画廊、模块目录、下单演示。
- 通用模块：`chat`、`social-feed`、`flip-calendar`、`api-quota`；通用游戏：`whack-jio`、`games`。
- API 余量模块：读取当前站点 New API Key 或账户余额的剩余/已用/总额，支持低余额提醒、自动刷新和 7 天余量趋势；`/manage` 可切换 Key 余量 / 账户余额模式。
- 余量历史：原始采样保留 30 天，按天聚合长期趋势，后台定期清理。
- 低余额通知：`/manage` 配置阈值、冷却、Webhook（通用/企业微信/钉钉）与邮件；余量查询成功后自动发送。
- AI OAuth：支持标准 OAuth 2.0 授权码流程，access/refresh token 加密保存并自动刷新；New API 无标准 OAuth 时仍用 API Key。
- 账号与多站点：邮箱密码注册/登录、HttpOnly Cookie 会话、`/sites` 站点列表与新建、`X-DS-Site` 切换、`site_members` owner 权限；演示账号 `demo@dreamsite.local` / `dreamsite123`。
- 账号安全：邮箱验证、重新发送验证、找回密码与一次性重置 token；SMTP 在 `/manage → 系统设置` 配置，开发环境未配置 SMTP 时会返回测试链接。
- OAuth 登录：GitHub / Google 授权码登录，Client ID/Secret 在 `/manage → 系统设置` 配置；按 OAuth 账号或邮箱匹配用户，自动创建默认站点。
- 登录限流：注册、登录、验证、找回密码按 IP 限流，阈值与窗口在系统设置中配置。
- 成员权限：`/manage` 邀请成员，支持 owner / editor / viewer；editor 可编辑身份与布局，viewer 只读。
- 公开站点：身份、布局、站点信息支持 `?site=slug`，首页会按当前站点加载身份；自定义域名待后续。
- 平台设置：`/manage` 底部可配置平台 SMTP、Public/Web 地址、邮箱验证、OAuth 登录与限流，需要 `DS_ADMIN_TOKEN`。
- 订单身份配置：`identity.json` 管理使用者 / 角色 / 欢迎语，template 与订单共用。
- 首页网格布局编辑：调整模块顺序、显示大小、隐藏/恢复；登录管理令牌后可保存到订单 `site_layout`，否则保存在浏览器。
- 订单 CLI：新建、校验、列表检查；示例订单 `DS-20261201-0001`。
- Go API：健康检查、站点配置、mock SSE 对话流。
- Go AI 客户端：New API / OpenAI-compatible chat、Ollama bge-m3 Embedding、ComfyUI client（暂不接线）。
- New API 已接进 `/api/v1/chat/stream`：配置 `AI_BASE_URL`/`AI_MODEL`/`AI_API_KEY` 后走真实流式；未配置回退 mock。
- 1Panel 部署：`backend/deployments/docker-compose.yml` 使用外部 `1panel-network`，默认连 `http://NewAPI:3000/v1`。
- 管理入口：`/manage` 可修改供应商、地址、模型、API Key、OAuth、余量模式与低余额通知，并测试连接；还可编辑使用者、角色、欢迎语。配置分别写入 `ai_bindings` / `site_ai_settings` / `site_identity` / `site_layout` / `site_notifications`。
- 前端代码分割：管理、主题、模块、下单页按路由懒加载，React / 图标 / Markdown 拆分为独立 chunk。
- 视觉检查脚本：桌面 / 平板 / 移动截图与横向溢出检测。
- 测试：Vitest（配置/模块注册表）+ Go httptest（健康检查/站点/SSE/CORS/余量/通知/OAuth）。
- 用户登录与多站点切换：MVP 已实现，设计稿见 [docs/10-user-auth-design.md](docs/10-user-auth-design.md)。

尚未实现：自定义域名/Host 路由、Redis 多实例状态、团队审计与运营代管、RSS 抓取、订单构建/部署、素材流水线、ComfyUI/TTS 接入。详见 [docs/08-implementation.md](docs/08-implementation.md)。

## 订单

```bash
npm run order:new -- --id DS-20261201-0002 --slug hikari-2 --name 光之间 \
  --character 月见澪 --initial 澪 --preset sakura-night \
  --modules chat,social-feed,games

npm run order:validate -- DS-20261201-0001
npm run orders:check
```

## 说明

- 部署地区：美国。
- 内容分级：全年龄。
- 演示角色、动态与对话均为虚构，不代表任何版权方。
