# 01 · 总体架构

## 1. 设计原则

1. **配置优先，代码最后**：80% 的订单只改 `site.config`、主题令牌、素材与内容 JSON。
2. **构建期组合，运行期校验**：模块按订单在构建时静态组合（可 tree-shake、可类型检查），运行期只做配置校验与能力协商；默认不做远程加载第三方代码。
3. **基座不认业务，模块不碰全局**：`baseline` 只提供主题、布局、槽位、路由、数据适配、错误隔离；业务逻辑都在 `modules/*` 与 `games/*`。
4. **前后端契约单一来源**：配置/模块 schema 用 Zod 定义，导出 JSON Schema 给 Go 校验；模块私有配置保持 `json.RawMessage`，避免 Go 端被模块绑架。
5. **订单隔离**：每个订单一个目录、一个构建产物、一个部署单元、一个租户 ID；客户数据不跨站点。
6. **可退化**：AI、语音、图片生成、外部消息源全部有降级路径；静态演示不依赖后端。

## 2. 目录结构

```text
DreamSite/
├─ package.json                    # npm workspaces（本机已有 npm 11；pnpm 可选）
├─ tsconfig.base.json
├─ docs/
├─ frontend/
│  ├─ baseline/                    # @dreamsite/baseline
│  │  ├─ src/
│  │  │  ├─ core/                  # createDreamSite, SiteProvider, 模块注册表
│  │  │  ├─ config/                # Zod schema, defineSite, 配置加载/校验
│  │  │  ├─ theme/                 # 令牌解析, CSS 变量注入, 明暗/季节主题
│  │  │  ├─ assets/                # 素材槽位解析, 响应式变体, 回退
│  │  │  ├─ layout/                # Shell, Header, Nav, PageFrame, Grid, 槽位
│  │  │  ├─ ui/                    # 无业务 UI 原子组件（按钮/卡片/弹窗/输入…）
│  │  │  ├─ chat/                  # 传输无关的对话壳（SSE/WebSocket 适配）
│  │  │  ├─ data/                  # HTTP / mock / static 数据适配器
│  │  │  ├─ platform/              # 错误边界, 权限, 埋点, i18n, 通知
│  │  │  └─ testing/               # fixtures, mock server, 渲染工具
│  │  ├─ schema/                   # 导出的 JSON Schema（提交仓库）
│  │  └─ package.json
│  ├─ modules/                     # @dreamsite/modules：通用业务模块
│  │  ├─ chat/
│  │  ├─ social-feed/
│  │  ├─ calendar/
│  │  └─ ...                       # 每个模块一个目录
│  └─ games/                       # @dreamsite/games：通用游戏
│     ├─ games/                    # 猜拳等轻量游戏
│     └─ whack-jio/                # 击 jio（可全屏）
│
├─ template/                       # 演示站（Vite app，mock/live 双模式）
├─ template/                       # 演示站（Vite app，mock/live 双模式）
│  ├─ src/routes/                  # 首页/主题/模块画廊/聊天演示/下单
│  ├─ src/mock/                    # 演示数据
│  └─ vite.config.ts
├─ business/
│  ├─ orders/
│  │  └─ DS-20261201-0001/
│  │     ├─ order.json             # 订单元数据、套餐、模块、域名、交付状态
│  │     ├─ site.config.ts         # 站点组合配置
│  │     ├─ theme/tokens.json      # 主题覆盖
│  │     ├─ content/*.json         # 角色卡、文案、纪念日、歌单…
│  │     ├─ assets/
│  │     │  ├─ manifest.json
│  │     │  └─ ...                 # 原图；构建时生成优化变体
│  │     ├─ modules/               # 该订单私有模块（可选）
│  │     └─ README.md              # 交付/验收/维护说明
│  ├─ shared/                      # 跨订单复用的品牌素材/片段
│  └─ scripts/                     # new / validate / dev / build / package
├─ backend/
│  ├─ cmd/api/                     # HTTP API
│  ├─ cmd/worker/                  # 异步任务
│  ├─ internal/
│  │  ├─ gateway/  auth/  site/  order/  chat/  character/  memory/
│  │  ├─ feed/  module/  media/  notify/  analytics/  admin/  ai/
│  │  ├─ jobs/  storage/  realtime/  observability/
│  │  └─ contracts/                # 嵌入的 JSON Schema + 生成的类型
│  ├─ migrations/
│  ├─ openapi/
│  └─ go.mod
└─ docs/
```

## 3. 技术选型

### 前端

| 项 | 选择 | 理由 |
| --- | --- | --- |
| 框架 | React 19 + TypeScript | 生态成熟，聊天/流式/组件库方案多；组件即函数，适合做模块契约 |
| 构建 | Vite | 启动与构建快，多入口/静态站简单；订单构建可脚本化 |
| 样式 | Tailwind CSS 4 + CSS 自定义属性 | 令牌可直接映射为 CSS 变量，主题切换成本最低；原子类便于模块隔离 |
| 基础组件 | Radix Primitives + 自研 token 皮肤 | 无样式、可访问性好，视觉完全可定制，不绑定某个设计系统 |
| 状态 | Zustand（站点/会话）+ TanStack Query（服务端数据） | 轻量；缓存、重试、失效策略成熟 |
| 路由 | React Router（数据路由） | 模块可注册路由；静态部署友好 |
| 表单/校验 | React Hook Form + Zod | 与配置 schema 共用 Zod |
| 动画 | Motion（Framer Motion）+ CSS | 页面过渡、角色待机、粒子背景；尊重 `prefers-reduced-motion` |
| 测试 | Vitest + Testing Library + Playwright | 单元、组件、E2E/视觉回归 |
| 包管理 | npm workspaces | 本机已有 npm 11，零额外安装；后续可平滑换 pnpm |
| 代码质量 | Biome（格式化 + lint）+ tsc | 单一工具、快；规则可逐步加严 |

> 备选：Vue 3 + Nuxt（SSG/SEO 更强）。如果团队更熟 Vue，可替换，但模块契约、主题令牌、订单组合方式不变。规划默认 React。

### 后端

| 项 | 选择 | 理由 |
| --- | --- | --- |
| 语言 | Go 1.26+ | 单二进制、并发/流式友好、部署简单 |
| HTTP | chi | 轻量、标准 `net/http` 兼容、中间件清晰 |
| 数据访问 | pgx + sqlc | SQL 显式、类型安全、无 ORM 魔法 |
| 迁移 | goose | 简单、可嵌入、CI 友好 |
| 校验 | JSON Schema（模块配置）+ go-playground/validator（核心字段） | 模块配置可插拔 |
| 认证 | 邮箱魔法链接 + OAuth + 会话 Cookie/JWT | 站主低门槛登录；访客可只读 |
| 任务 | asynq（Redis） | 抓取、摘要、向量化、TTS、定时消息 |
| 缓存 | Redis | 会话、限流、Feed 缓存、任务队列 |
| 数据库 | PostgreSQL 17 + pgvector | 关系数据 + 向量检索一套搞定 |
| 对象存储 | S3 兼容（R2/MinIO/OSS/COS） | 素材、语音、导出包 |
| 可观测 | OpenTelemetry + Prometheus + Sentry | 按请求追踪 token 成本与延迟 |
| 文档 | OpenAPI 3.1 + `openapi-typescript` 生成前端客户端 | 契约不漂移 |
| 部署 | Docker + Caddy/Traefik | 自动 TLS、多域名、预览环境 |

### AI 服务层（外部服务 + Go 编排）

不单独维护 Python 业务后端。AI 能力按「外部服务/容器 + Go 编排」接入：

| 能力 | 方案 | 说明 |
| --- | --- | --- |
| 对话 / 摘要 | **New API（默认）** / OpenAI-compatible / Ollama `/v1` | Go 直接调用 SSE 流 |
| Embedding | Ollama `/api/embed`（bge-m3 567M，1024 维）或 `/v1/embeddings` | 写入 pgvector；维度随模型固定 |
| 图像生成 | ComfyUI HTTP/WebSocket | 暂缓接入；Go 队列 + workflow 模板 + 产物入 S3 |
| 内容审核 | 规则 + 云审核 + 可选 Ollama | 不依赖 Python |
| TTS / ASR / 重排 / OCR | 外部容器 | 暂缓接入；Go 通过 HTTP 调用 |
| AI 凭证 | 用户级绑定（New API 默认） | 一个用户多个产品可复用同一绑定 |

所有能力服务都是独立进程/容器，不是第二套业务后端；Go API/Worker 只负责编排、鉴权、配额与落库。

## 4. 组合模型（核心）

### 4.1 站点配置

```ts
// business/orders/DS-20261201-0001/site.config.ts
import { defineSite } from '@dreamsite/baseline/config';
import identity from './content/identity.json';
import tokens from './theme/tokens.json';

export default defineSite({
  schemaVersion: 1,
  site: {
    slug: 'hikari',
    name: '光之间',
    domain: 'hikari.example.com',
    locale: 'zh-CN',
    timezone: 'Asia/Shanghai',
    visibility: 'private',          // private | unlisted | public
  },
  identity,                          // 使用者/角色/欢迎语：订单配置，非 AI 生成
  theme: {
    preset: 'sakura-night',
    mode: 'auto',                   // light | dark | auto
    tokens,                         // 仅覆盖需要的令牌
    background: { type: 'particles', effect: 'sakura', density: 0.4 },
  },
  assets: { manifest: './assets/manifest.json' },
  content: {
    character: './content/character.json',
    anniversaries: './content/anniversaries.json',
  },
  layout: {
    preset: 'magazine',
    regions: {
      hero: ['character-hero'],
      main: ['chat', 'diary'],
      aside: ['social-feed', 'anniversary'],
      footer: ['site-meta'],
    },
  },
  modules: [
    { id: 'chat', enabled: true, slot: 'main', order: 10, size: 'lg',
      config: { model: 'site-default', streaming: true, tts: false } },
    { id: 'social-feed', enabled: true, slot: 'aside', order: 20, size: 'md',
      config: { mode: 'aggregate', sources: ['weibo', 'bilibili', 'x'], pageSize: 20 } },
    { id: 'games', enabled: true, slot: 'main', order: 30, size: 'md',
      config: { games: ['quiz', 'memory'], dailyLimit: 3 } },
  ],
  features: {
    guestbook: false,
    analytics: true,
    push: false,
  },
});
```

### 4.2 构建期组合

```text
order/site.config.ts
        │  zod 校验 + 模块 manifest 兼容性检查
        ▼
生成虚拟模块表 virtual:dreamsite-modules
        │  仅包含启用的模块；私有模块走 @order-modules 别名
        ▼
Vite 构建 → dist/orders/DS-.../（静态资源 + config.json）
        │
        ▼
CDN/对象存储；API 地址来自运行时 /runtime-config.json（不含密钥）
```

- 启用模块通过**静态 import 表**注册，保证 tree-shaking 与类型安全。
- 订单私有模块放在 `business/orders/<id>/modules/`，通过 Vite alias `@order-modules` 注入；不允许订单模块改 `baseline` 源码。
- 同一订单可产出多套主题预览（`?theme=` 仅预览环境可用）。
- 运行期仍从 `/api/v1/site/config` 拉取动态开关（公告、紧急关闭模块、配额状态），但**服务端始终做最终权限判定**。

### 4.3 模块契约（概念）

```ts
export interface DreamModule {
  manifest: {
    id: string;                     // 全局唯一，如 social-feed
    name: string;
    version: string;                // semver
    apiVersion: 1;                  // 契约版本
    minBaseline: string;
    category: 'companion' | 'content' | 'play' | 'record' | 'create' | 'decor' | 'social' | 'system';
    description: string;
    icon: string;
    slots: SlotId[];                // 允许放置的区域
    sizes: ('sm' | 'md' | 'lg' | 'full')[];
    routes?: RouteDef[];
    nav?: NavItem;
    capabilities: Capability[];     // ai:chat, feed:read, media:mic, notify:push...
    permissions: Permission[];      // 构建期声明，运行期校验
    configSchema: ZodType;
    defaultConfig: unknown;
    data: {                         // 数据生命周期
      collections: string[];
      exportable: boolean;
      deleteOnUninstall: boolean;
    };
    aiTools?: ToolDef[];            // 可被角色调用的工具（服务端注册）
  };
  Component:
    | React.ComponentType<ModuleProps>
    | React.LazyExoticComponent<React.ComponentType<ModuleProps>>;
  Settings?:
    | React.ComponentType<ModuleSettingsProps> // 后台配置 UI（可选）
    | React.LazyExoticComponent<React.ComponentType<ModuleSettingsProps>>;
  adapters?: { mock?: unknown; http?: unknown };
}
```

模块生命周期：`validate → resolve assets → mount（错误边界内）→ suspend（不可见时）→ uninstall（按策略保留或删除数据）`。

### 4.4 插拔层级

| 层级 | 能力 | 谁来做 | 是否需要改代码 |
| --- | --- | --- | --- |
| L0 | 开关模块 | 站主/运营 | 否 |
| L1 | 调整槽位、顺序、尺寸 | 站主/运营 | 否 |
| L2 | 换主题、令牌、素材 | 运营/设计 | 否 |
| L3 | 模块配置变体（如单平台/聚合） | 运营 | 否 |
| L4 | 订单私有模块 | 开发 | 是（仅订单目录） |
| L5 | 远程第三方模块 | — | 暂不支持（安全/版本风险） |

## 5. 前端运行时

### 5.1 分层

- `createDreamSite(config)`：校验配置、合并主题、构建模块表、注册路由、注入 Provider。
- `SiteProvider`：站点信息、主题、素材、权限、i18n、API 客户端、当前用户。
- `ModuleHost`：按槽位渲染，带错误边界、懒加载、骨架屏、可见性暂停。
- `ChatShell`：只负责消息列表、输入、流式状态、重试、附件；具体人格/记忆由 `chat` 模块与后端决定。
- `DataAdapter`：`http`（生产）、`mock`（演示/测试）、`static`（纯静态导出）。

### 5.2 主题

三层令牌：**primitive → semantic → component**。

```text
--ds-color-rose-500          /* primitive */
--ds-color-brand             /* semantic = rose-500 */
--ds-chat-bubble-user-bg     /* component = brand */
```

- 主题 JSON 只允许覆盖令牌，不写选择器；避免主题之间互相污染。
- 明暗模式通过 `data-mode` 切换；季节/节日通过 `data-season` 叠加。
- 组件样式只消费语义/组件令牌，不直接写死颜色，保证换肤完整。
- 对比度构建期检查（WCAG AA），不达标给警告。

### 5.3 布局

- 12 栏响应式网格 + 具名区域（`hero/main/aside/footer/floating`）。
- 模块声明可用槽位与尺寸；运营可拖拽排序（P2 可视化配置台）。
- 移动端优先：模块可配置 `mobile: hidden|stack|drawer`。
- 使用容器查询适配「同模块出现在侧栏/主区」两种宽度。

### 5.4 性能与可访问性

- 路由级与模块级代码分割；首屏只加载 hero + chat。
- 图片：AVIF/WebP 多尺寸、`srcset`、模糊占位、首屏预加载；视频背景按需加载。
- 字体：子集化 + `font-display: swap`；中文字体优先系统字体，必要时按字重子集。
- 目标：4G 下 LCP < 2.5s，CLS < 0.1，INP < 200ms；低端机关闭粒子/视频背景。
- 键盘可达、焦点可见、`prefers-reduced-motion`、语义化标题、图片 alt（素材清单必填）。

## 6. 前后端契约

### 6.1 Schema 单一来源

```text
frontend/baseline/src/config/schema.ts  (Zod)
        │ npm run schema:export
        ├─→ frontend/baseline/schema/*.json      （前端校验/文档）
        └─→ backend/internal/contracts/*.json    （go:embed，运行期校验）
```

- 核心字段（site/theme/layout/modules 元信息）Go 侧有结构体。
- 模块 `config` 在 Go 侧是 `json.RawMessage`，用模块 manifest 提供的 JSON Schema 校验；这样新增模块不需要改后端类型。
- 模块后端能力（API/工具/数据集合）通过 manifest 的 `aiTools`/`data` 声明，Go 启动时加载并做冲突检测。

### 6.2 API 风格

- REST + JSON；流式对话用 SSE。
- 站点解析：优先 `Host`（自定义域名），其次 `X-Site-Slug`（预览环境），最后路径前缀（本地开发）。
- 版本前缀 `/api/v1`；破坏性变更升 `/api/v2`。
- 错误统一 `{ error: { code, message, requestId, details? } }`。
- 前端客户端由 OpenAPI 生成，禁止手写重复类型。

```text
GET  /api/v1/site
GET  /api/v1/site/config
GET  /api/v1/characters
POST /api/v1/chat/conversations
POST /api/v1/chat/conversations/{id}/messages/stream   (SSE)
GET  /api/v1/feeds
GET  /api/v1/feeds/{id}/items
GET  /api/v1/modules/{moduleId}/data/{collection}
POST /api/v1/modules/{moduleId}/actions/{action}
```

## 7. 部署拓扑

### 7.1 标准托管（多租户）

```text
客户域名 ──CNAME──> CDN/边缘 ──> 静态站点（每订单一个 dist）
                        │
                        └── /api/* ──> Go API（按 Host 解析 site_id）
                                        ├─ PostgreSQL + pgvector
                                        ├─ Redis（缓存/队列/限流）
                                        ├─ S3（素材/语音/导出）
                                        └─ New API / Ollama / ComfyUI / TTS 容器 / RSSHub
```

### 7.2 买断/高隐私（单租户）

每个订单独立 `docker compose`：`web + api + worker + postgres + redis + minio`。数据不与其他客户混放，适合高要求客户。

### 7.3 环境

| 环境 | 域名 | 数据 | 说明 |
| --- | --- | --- | --- |
| dev | localhost | seed/mock | 无需外部 Key，mock 适配器 |
| preview | `preview-{order}.dreamsite.app` | 独立库/租户 | `noindex` + Basic Auth，给客户验收 |
| staging | `staging-{order}.dreamsite.app` | 脱敏数据 | 上线前回归 |
| prod | 客户域名 | 正式数据 | 备份、监控、告警 |

## 8. 安全与隐私基线

- 站点隔离：所有查询强制带 `site_id`；可选 PostgreSQL RLS 兜底。
- 密钥：AI Key、RSSHub Token、OAuth Secret 存密钥管理/加密字段，永不进前端产物。
- 上传：类型/尺寸/内容校验、图片重编码、恶意文件扫描、配额。
- 外部抓取：SSRF 防护（禁内网/元数据地址）、超时、限流、重定向白名单。
- 对话：传输 TLS；敏感内容字段级加密；运营查看需授权 + 审计。
- 前端：CSP、无 `dangerouslySetInnerHTML`（Feed 内容统一 sanitize 后渲染）、依赖审计。
- 合规：隐私政策、数据导出、账号删除、素材授权记录、版权下架通道。

## 9. 关键架构决策摘要

| 决策 | 选择 | 备选 | 原因 |
| --- | --- | --- | --- |
| 前端框架 | React + Vite | Vue/Nuxt、Next.js | 模块化与静态部署简单；演示站 SEO 可后续预渲染 |
| 组合方式 | 构建期静态组合 | 运行时远程模块 | 安全、可类型检查、可 tree-shake |
| 后端形态 | Go 模块化单体 | 微服务 | 初期团队小，单体交付/排障成本低，边界清晰后可拆 |
| 数据 | Postgres + pgvector | MySQL + 独立向量库 | 少一个组件，事务一致 |
| 模块配置 | JSON Schema + RawMessage | Go 结构体 | 模块可插拔，不频繁改后端 |
| 多租户 | 共享库 + site_id（可选单租户） | 每站独立库 | 成本与隔离平衡 |
