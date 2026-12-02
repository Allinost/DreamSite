# 08 · 当前实现状态（Phase 0）

> 更新时间：2026-12-01。原则是「先跑通一条最小链路，再逐步替换 mock」。

## 已落地

| 区域 | 内容 | 状态 |
| --- | --- | --- |
| 工作区 | npm workspaces（`frontend/baseline`、`frontend/modules`、`frontend/games`、`template`）、TypeScript、Biome | 可用 |
| 模板基座 | 站点配置 schema、`defineSite`、模块注册表、槽位布局、错误边界、页面框架 | 可用 |
| 主题系统 | 10 套主题预设（含 paw-orange / paw-blue）、三层令牌、明暗主题预设、CSS 变量注入 | 可用 |
| 组件 | Button/Card/Badge/Avatar/SectionHeading、ChatShell、Region/ModuleHost | 可用 |
| 演示站 | 狗狗女王/兔兔主题、网格首页、聊天、动态、击 jio、翻页日历、主题画廊、模块目录、下单演示页 | 可用 |
| 模块 | `chat`（mock/HTTP 双传输）、`social-feed`（聚合/单平台 + 自定义 items）、`flip-calendar`（翻页日历） | 可用 |
| 游戏 | `whack-jio`（不规则 16 洞击 jio，可全屏）、`games`（猜拳） | 可用 |
| 首页网格 | 12/6/1 栏响应式网格、顺序/大小/隐藏编辑、localStorage 持久化 | 可用 |
| 模板视觉 | 白色毛茸茸狗 jio + 粉色肉垫背景、paw-orange 默认、paw-blue 备选 | 可用 |
| 数据 | SSE 解析器、API client（`streamChat`） | 可用 |
| 订单 CLI | `order:new`、`order:validate`、`orders:check`、示例订单 | 可用 |
| Go API | chi、结构化日志、CORS、`/healthz`、`/site`、`/site/config`、mock SSE `/chat/stream` | 可用 |
| 本地依赖 | Postgres 17 / Redis 8 / MinIO 的 dev compose | 已提供 |
| 响应式 | 桌面 1440 / 平板 768 / 手机 390 三端检查，无横向溢出 | 可用 |
| 视觉检查 | Playwright Core + 本地 Chrome，桌面/平板/移动截图与溢出检测 | 可用 |
| AI 客户端 | New API/OpenAI-compatible chat、Ollama bge-m3 Embedding、ComfyUI Queue/History/View | 可用 |
| AI 供应商工厂 | 默认 `new-api`，可切 OpenAI-compatible / Ollama；Embedding 默认 Ollama | 可用 |
| New API 接线 | Go chat handler 按设置解析 provider；未配置回退 mock | 可用 |
| 订单身份配置 | `identity`（使用者/角色/欢迎语）落到 `content/identity.json`，template 与订单共用 | 可用 |
| 身份管理 | `/manage` 内编辑使用者/角色/欢迎语，保存到 `site_identity`；前端运行时覆盖 | 可用 |
| 布局管理 | 首页编辑模式可保存顺序/大小/显隐到 `site_layout`；公开读取并运行时应用 | 可用 |
| API 余量 | `api-quota` 模块显示 New API Key 或账户余额、已用/总额、低余额提醒、7 天趋势与自动刷新 | 可用 |
| 余量历史 | `quota_snapshots` 原始采样 + `quota_daily` 按天聚合；原始数据保留 30 天，后台每 6 小时清理 | 可用 |
| 低余额通知 | `/manage` 配置阈值、冷却、Webhook（通用/企业微信/钉钉）与邮件；查询成功后自动发送 | 可用 |
| AI OAuth | 标准 OAuth 2.0 授权码流程、state 校验、access/refresh token 加密、自动刷新 | 可用（需供应商支持） |
| 账号系统 | 邮箱密码注册/登录/退出、PBKDF2-SHA256、HttpOnly Cookie 会话、30 天有效 | 可用（MVP） |
| 邮箱流程 | 邮箱验证、重新发送验证、找回密码、一次性 token；SMTP 未配置时开发环境返回操作链接 | 可用 |
| 平台设置 | `/manage` 系统设置面板配置 SMTP、Public/Web 地址、邮箱验证开关、GitHub/Google OAuth 与测试邮件；需要平台管理令牌 | 可用 |
| OAuth 登录 | GitHub / Google 登录、state 校验、按 OAuth 账号/邮箱匹配、自动创建用户与默认站点 | 可用 |
| 登录限流 | 注册/登录/验证/找回密码按 IP 限流，阈值与窗口在系统设置中配置 | 可用 |
| 成员权限 | 邀请已有用户/邮箱链接、owner/editor/viewer 角色、按角色限制管理 API | 可用 |
| 公开站点 | 首页、身份、布局支持 `?site=slug`；当前站点可从管理端切换 | 可用（slug） |
| 多站点 | 一个账号多个站点、站点列表/新建、`X-DS-Site` 切换、`site_members` 权限校验 | 可用（owner/editor/viewer） |
| 管理功能 | `/manage` 页面 + AI 配置 + 测试连接 + 订单身份 + 通知 + OAuth | 可用 |
| PostgreSQL | `users` / `sites` / `ai_bindings` / `site_ai_settings` / `site_identity` / `site_layout` / `quota_snapshots` / `quota_daily` / `site_notifications` 自动建表 | 可用 |
| 1Panel 部署 | compose 使用外部 `1panel-network`，容器名连接 `http://NewAPI:3000/v1` | 可用 |
| 凭证加密 | AES-256-GCM、Last4、SHA-256 Fingerprint | 可用 |
| 自动化测试 | Vitest（schema/registry）+ Go httptest（health/site/SSE/CORS/AI 客户端） | 可用 |
| 构建 | `npm run typecheck` / `lint` / `test` / `test:go` / `build` 全绿 | 可用 |

## 本地启动

```bash
npm install

# 终端 1：演示站
npm run dev          # http://localhost:5173

# 终端 2：Go API（可选，聊天默认走 mock）
npm run api          # http://localhost:8080

# 可选：本地依赖
docker compose -f backend/deployments/docker-compose.dev.yml up -d

# 验证
npm run check
npm run visual:check
npm run order:validate -- DS-20261201-0001
```

## 当前目录

```text
frontend/
├─ baseline/
│  └─ src/
│     ├─ config/        # SiteConfig Zod schema + defineSite
│     ├─ core/          # registry, defineModule, SiteProvider, DreamSiteApp
│     ├─ theme/         # 10 presets, ThemeProvider, CSS vars
│     ├─ layout/        # Header/Footer/Hero/PageFrame/Region/ModuleHost
│     ├─ ui/            # Button/Card/Badge/Avatar/SectionHeading
│     ├─ chat/          # ChatShell（传输无关）
│     ├─ data/          # SSE parser + API client
│     └─ styles.css
├─ modules/            # @dreamsite/modules
│  ├─ chat/            # AI 对话模块（mock 流式 + HTTP transport）
│  ├─ social-feed/     # 社媒动态（聚合/单平台，可传自定义 items）
│  ├─ calendar/        # 通用翻页日历
│  └─ catalog.ts       # 模块功能地图
└─ games/              # @dreamsite/games
   ├─ games/           # 猜拳等轻量游戏
   └─ whack-jio/       # 击 jio，可全屏

template/
├─ public/paw-pattern.svg  # 白毛狗 jio + 粉色肉垫背景
└─ src/pages/
   ├─ TemplateHomePage.tsx # 网格首页与布局编辑
   └─ ManagePage.tsx       # AI 供应商管理

template/               # 演示站（site.config + pages + mock）
business/               # 订单模板、CLI、示例订单
backend/                # Go API 骨架 + dev compose
```

## 关键实现说明

### 模块组合

`SiteConfig.modules` 只写模块 ID、槽位、顺序、尺寸和配置。`DreamSiteApp` 在启动时：

1. `createModuleRegistry` 检查重复 ID 与 `apiVersion`。
2. `resolveModules` 用模块 manifest 的 Zod schema 校验配置。
3. 按槽位渲染 `ModuleHost`，每个模块独立错误边界 + Suspense。

### 主题

`ThemeProvider` 用 `useLayoutEffect` 在首次绘制前写入 CSS 变量，避免「先黑后亮」的闪烁；主题切换即时生效。10 套预设都在 `frontend/baseline/src/theme/presets.ts`。

### 对话

- 默认 `transport: 'mock'`：前端逐字模拟流式，静态部署也能演示。
- 改 `transport: 'http'` 后请求 `POST /api/v1/chat/stream`，解析 SSE 的 `meta/delta/state/done/error`。
- Go 端当前返回 mock 回复，下一步替换为真实模型 provider。

### 订单

`business/scripts/new-order.mjs` 从模板生成订单目录；`validate-order.mjs` 检查文件、模块一致性、授权与疑似密钥。示例订单 `DS-20261201-0001` 可作参考。

## 已知限制

- 未配置 AI 时聊天走 mock；已配置时走 New API。还没有系统提示词、记忆、审核、配额与消息落库。
- 当前不引入 Python 边车；New API / Ollama / ComfyUI / TTS 等全部作为外部服务或容器。
- 管理功能当前支持账号会话与 `DS_ADMIN_TOKEN` 双栈：登录用户按 `site_members` 校验站点权限，平台运营仍可用管理令牌应急。
- 账号系统是 MVP：已有邮箱密码注册/登录、HttpOnly Cookie 会话、退出、邮箱验证、找回密码、GitHub/Google 登录、成员邀请与多站点切换；团队审计与运营代管尚未实现。
- 登录限流是单实例内存计数，多实例部署前需要迁移到 Redis；OAuth state 同样保存在单实例内存。
- 公开站点目前支持 `?site=slug` 与 `X-DS-Site`，自定义域名/Host 路由尚未接入；首页品牌文案仍来自 template 静态配置。
- 邮箱验证和找回密码依赖 `/manage → 系统设置` 里的 SMTP；未配置 SMTP 时，开发环境会在接口响应中返回一次性链接，生产环境不会返回。
- 平台设置面板需要 `DS_ADMIN_TOKEN`；普通站点 owner 无法修改平台级 SMTP。
- 管理页的公开首页仍使用 template 固定站点；多站点切换目前作用于管理 API 与配置，公开站点按域名/slug 路由待后续接入。
- OAuth 账号授权已支持标准 OAuth 2.0 授权码流程；New API 若没有标准 OAuth 端点，仍使用 API Key。OAuth state 存在单实例内存中，多实例部署前需要改为 Redis/数据库。
- ComfyUI 与 TTS 暂缓，不在当前阶段。
- Go API 已有 AI 配置 + `site_identity` + `site_layout` 等表；还没有认证、限流、角色/对话/Feed 表、OpenAPI。
- `order:dev/build/package` 尚未实现；订单当前只完成「建档 + 校验」。
- 首页布局支持保存到 `site_layout`，但仍需管理令牌；没有令牌时只保存在浏览器 localStorage。
- API 余量模块需要管理令牌才能读取；默认读模型 Key 的 `/api/usage/token/`，账户总余额可在 `/manage` 切换到账户模式并填写系统访问令牌 + 用户 ID（环境变量 `NEW_API_SYSTEM_TOKEN` / `NEW_API_USER_ID` 仍可作为平台兜底）。
- 低余额通知由余量查询触发，没有独立定时巡检；站点长时间无人打开首页时不会主动检查。
- 余量原始采样保留 30 天，30 天以上趋势使用 `quota_daily` 聚合；聚合点保留最近一个样本，不做均值。
- 前端已按页面懒加载并拆分 React / 图标 / Markdown vendor chunk，构建不再出现 500KB 警告。
- 素材流水线（压缩/AVIF/九宫格/blurhash）尚未实现。
- 动态数据是前端 mock，没有 RSS/RSSHub 抓取。
- 小游戏：猜拳 + 击 jio 可用，翻牌是占位。
- 主题令牌只覆盖语义色/字体/圆角/阴影/动效，组件级九宫格素材还没接入。
- 只有单元/接口测试与本地视觉脚本；E2E 与视觉回归尚未接入 CI。

## 下一步（按顺序）

1. **用户级 binding**：把当前站点级平台 binding 扩展为用户多 binding + 站点选择。
2. **认证与站点解析**：magic link / session、Host → site_id、角色权限与配额。
3. **聊天落库与系统提示词**：角色卡、记忆、`conversations`/`messages` 表；流式落库。
4. **Postgres 迁移**：characters、memory、feed 表；切 goose 版本化。
5. **OAuth**：New API 账号授权与 refresh token 加密。
6. **Feed**：RSS/RSSHub 抓取、去重、清洗、未读、单平台/聚合。
7. **订单构建**：`order:dev/build/package`，按订单生成 Vite 入口与预览环境。
8. **素材流水线**：manifest 校验、变体生成、九宫格、回退。
9. **测试与 CI**：补 Playwright E2E、视觉回归、schema 契约检查，接入 GitHub Actions。
