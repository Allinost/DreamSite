# 03 · 视觉定制体系

## 1. 目标

让「背景、Logo、图标、组件背景」这类视觉定制**不进入业务代码**：

- 客户/设计交付一组**素材 + 一份清单**；
- 运营选择/微调**主题令牌**；
- 构建脚本完成校验、压缩、响应式变体、回退与打包；
- 站点自动应用，且明暗/移动端/低端机都有正确降级。

## 2. 三层结构

```text
订单素材（原始文件）
   ↓ 校验 + 优化 + 命名
素材槽位（semantic slot）
   ↓ 映射
主题令牌（design tokens）
   ↓ 注入
CSS 变量（component tokens） → 组件消费
```

- **原始素材**只放在 `business/orders/<id>/assets/`，不直接引用路径，避免换格式/换尺寸时改代码。
- **素材槽位**是稳定契约，例如 `chat.bubble.character`；文件叫什么无所谓。
- **主题令牌**控制颜色、字体、圆角、阴影、动效；组件只消费语义令牌。

## 3. 素材槽位清单

### 3.1 站点级

| 槽位 | 用途 | 建议规格 | 必需 | 回退 |
| --- | --- | --- | --- | --- |
| `site.background.desktop` | 桌面主背景 | 2560×1440，AVIF/WebP，≤ 600KB | 是 | 主题渐变 |
| `site.background.mobile` | 移动端主背景 | 1080×1920，≤ 350KB | 否 | 桌面图裁切 |
| `site.background.video` | 视频背景（可选） | WebM/MP4，≤ 8MB，≤ 20s，循环 | 否 | 静态背景 |
| `site.background.overlay` | 背景压暗/噪点/纹理 | 平铺 PNG/WebP 或 CSS | 否 | 主题默认 |
| `site.logo` | 主 Logo | SVG 优先；PNG 512×512（透明） | 是 | 站名文字 |
| `site.logo.mark` | 方形图标/头像 | 512×512，透明 | 否 | `site.logo` |
| `site.favicon` | 浏览器图标 | 32/180/512 PNG + `favicon.svg` | 是 | 生成字母图标 |
| `site.wordmark` | 站名标准字 | SVG | 否 | 字体排版 |
| `site.loader` | 加载动画 | SVG/Lottie/APNG | 否 | 主题 spinner |
| `site.opening` | 开场动画 | 视频/序列帧/Lottie | 否 | 淡入 |
| `site.share-card` | 分享 OG 图 | 1200×630 | 否 | 自动生成 |
| `site.empty-state` | 空状态插画 | SVG/WebP | 否 | 通用插画 |
| `site.error-state` | 404/错误插画 | SVG/WebP | 否 | 通用插画 |

### 3.2 图标

| 槽位 | 用途 | 规格 |
| --- | --- | --- |
| `icon.nav.*` | 导航图标（home/chat/feed/game/diary/gallery/settings…） | SVG 24×24，`currentColor` |
| `icon.action.*` | 操作图标（send/like/bookmark/share/edit/delete…） | SVG 24×24 |
| `icon.status.*` | 状态图标（online/typing/locked/unread…） | SVG 20×20 |
| `icon.module.*` | 模块图标 | SVG 24×24 或 48×48 |

> 图标必须提供 `currentColor` 版本；如需多色图标，另设 `icon.*.color` 槽位，不要用彩色 PNG 代替。

### 3.3 组件皮肤

| 槽位 | 用途 | 规格 |
| --- | --- | --- |
| `component.card.bg` | 内容卡片底 | 九宫格 PNG/WebP 或纯 CSS |
| `component.panel.bg` | 侧栏/面板底 | 同上 |
| `component.modal.bg` | 弹窗底 | 同上 |
| `component.button.bg` | 按钮常态 | 九宫格或 CSS |
| `component.button.hover` | 按钮悬停 | 可选 |
| `component.button.active` | 按钮按下 | 可选 |
| `component.button.disabled` | 禁用态 | 可选 |
| `component.input.bg` | 输入框底 | 九宫格或 CSS |
| `component.badge.bg` | 徽章/标签底 | 可选 |
| `component.tooltip.bg` | 提示气泡底 | 可选 |
| `component.divider` | 分割线/花边 | 平铺或 SVG |
| `component.scrollbar` | 滚动条 | CSS/九宫格 |
| `component.checkbox` | 勾选框 | SVG 两态 |
| `component.radio` | 单选框 | SVG 两态 |
| `component.progress` | 进度条/好感度条 | 九宫格 |

> 「九宫格」素材需在清单里声明 `slice: [top, right, bottom, left]`，构建时生成 `border-image` 或 CSS `border-image-slice`。

### 3.4 对话与角色

| 槽位 | 用途 | 规格 |
| --- | --- | --- |
| `chat.background` | 对话区背景 | 1920×1080 或平铺 |
| `chat.bubble.user` | 站主气泡 | 九宫格，含箭头方向 |
| `chat.bubble.character` | 角色气泡 | 九宫格 |
| `chat.bubble.system` | 系统提示 | 可选 |
| `chat.avatar.user` | 站主头像 | 256×256 |
| `chat.avatar.character` | 角色头像 | 256×256 |
| `chat.sticker.*` | 表情/贴纸 | 512×512，透明 |
| `chat.reaction.*` | 快捷回应 | 128×128 |
| `character.portrait` | 半身像 | 1200×1600，透明 |
| `character.standing` | 全身立绘 | 1600×2400，透明 |
| `character.expression.*` | 表情差分（开心/害羞/生气/难过…） | 与立绘同尺寸 |
| `character.chibi` | Q 版形象 | 800×800 |
| `character.background` | 角色展示区背景 | 1920×1080 |

### 3.5 氛围与多媒体

| 槽位 | 用途 | 规格 |
| --- | --- | --- |
| `decor.frame` | 页面边框/角饰 | SVG/九宫格 |
| `decor.corner.*` | 四角装饰 | SVG |
| `decor.divider` | 章节分割 | SVG/平铺 |
| `decor.particle.*` | 粒子贴图（花瓣/星星/雪） | 128×128 透明 |
| `cursor.default` / `cursor.pointer` | 自定义光标 | 32×32 PNG/Cur |
| `media.placeholder` | 图片占位 | 800×600 |
| `media.album-frame` | 相框 | 九宫格 |
| `audio.bgm` | 背景音乐 | MP3/OGG，≤ 8MB，循环 |
| `audio.sfx.click` | 点击音 | ≤ 100KB |
| `audio.sfx.message` | 消息音 | ≤ 200KB |
| `audio.sfx.notify` | 提醒音 | ≤ 200KB |

> 音频必须有音量默认值与静音开关；BGM 不自动播放（浏览器策略 + 用户习惯），首次交互后淡入。

## 4. 素材清单（manifest）

```json
{
  "schemaVersion": 1,
  "orderId": "DS-20261201-0001",
  "license": {
    "confirmed": true,
    "note": "客户提供并确认拥有使用权；字体使用系统字体。",
    "sources": [
      { "slot": "site.background.desktop", "author": "客户委托", "license": "owned" }
    ]
  },
  "slots": {
    "site.background.desktop": {
      "file": "backgrounds/main.webp",
      "focal": [0.5, 0.4],
      "alt": "夜色下的樱花庭院",
      "variants": { "mobile": "backgrounds/main-mobile.webp" }
    },
    "site.logo": {
      "file": "brand/logo.svg",
      "alt": "光之间"
    },
    "site.favicon": {
      "file": "brand/favicon.svg",
      "variants": { "png32": "brand/favicon-32.png", "apple": "brand/apple-touch-icon.png" }
    },
    "component.card.bg": {
      "file": "ui/card.webp",
      "slice": [24, 24, 24, 24],
      "repeat": "stretch"
    },
    "chat.bubble.character": {
      "file": "ui/bubble-character.webp",
      "slice": [28, 32, 28, 36]
    },
    "cursor.default": {
      "file": "decor/cursor.png",
      "hotspot": [4, 4]
    },
    "audio.bgm": {
      "file": "audio/theme.mp3",
      "loop": true,
      "volume": 0.25
    }
  }
}
```

构建时额外生成 `assets.generated.json`（不提交）：包含哈希、多尺寸路径、blurhash、主色、字节大小。

## 5. 主题令牌

### 5.1 分层

```css
:root {
  /* primitive */
  --ds-rose-50: #fff5f8;
  --ds-rose-500: #e8a0bf;
  --ds-rose-900: #6d2f47;

  /* semantic */
  --ds-color-brand: var(--ds-rose-500);
  --ds-color-bg: #fffafc;
  --ds-color-text: #3b2730;
  --ds-color-muted: #8a6b76;
  --ds-color-border: #f0d7e1;

  /* component */
  --ds-card-bg: #ffffff;
  --ds-card-radius: 24px;
  --ds-chat-bubble-user-bg: var(--ds-color-brand);
  --ds-chat-bubble-character-bg: #ffffff;
}
```

### 5.2 令牌结构

```json
{
  "meta": { "name": "樱夜", "base": "sakura-night", "mode": "dark" },
  "color": {
    "brand": { "50": "#fff5f8", "500": "#e8a0bf", "900": "#6d2f47" },
    "bg": { "base": "#140f1a", "elevated": "#1d1626", "overlay": "#0d0912" },
    "text": { "base": "#f7eef3", "muted": "#b9a3b1", "inverse": "#2a1722" },
    "accent": { "gold": "#e7c27d", "sakura": "#f3b6cc" }
  },
  "font": {
    "display": "\"Noto Serif SC\", serif",
    "body": "\"Noto Sans SC\", system-ui, sans-serif",
    "hand": "\"LXGW WenKai\", cursive"
  },
  "radius": { "sm": "10px", "md": "18px", "lg": "28px", "pill": "999px" },
  "shadow": {
    "card": "0 12px 40px rgba(80, 20, 50, 0.18)",
    "glow": "0 0 24px rgba(232, 160, 191, 0.35)"
  },
  "motion": { "fast": "160ms", "base": "240ms", "slow": "480ms", "ease": "cubic-bezier(.22,.61,.36,1)" },
  "component": {
    "card": { "blur": "12px", "opacity": 0.86 },
    "chat": { "maxWidth": "760px", "bubbleRadius": "20px" }
  }
}
```

### 5.3 规则

- 只允许覆盖令牌，不允许写 CSS 选择器；避免订单之间样式泄漏。
- 所有颜色需通过对比度检查；正文对比度 ≥ 4.5:1，大字 ≥ 3:1。
- 字体只允许：系统字体、开源可商用字体、客户提供商用授权字体；构建时记录来源。
- 动效默认尊重 `prefers-reduced-motion`；低端机自动降级。
- 主题可继承：`base` 指向内置预设，订单只写差异，减少维护。

## 6. 内置主题预设（10 套）

| ID | 名称 | 气质 | 关键词 |
| --- | --- | --- | --- |
| `sakura-night` | 樱夜 | 深色、暧昧、花瓣 | 夜、樱、玫红、金 |
| `starlit` | 星穹观测 | 深蓝、星图、静谧 | 星、银河、冷光 |
| `film-diary` | 复古胶片 | 暖黄、颗粒、手帐 | 胶片、纸张、棕色 |
| `gothic-rose` | 暗黑哥特 | 黑红、蕾丝、玫瑰窗 | 哥特、烛光、酒红 |
| `forest-letter` | 森系信笺 | 绿、木纹、清新 | 森林、苔藓、晨雾 |
| `cyber-neon` | 赛博霓虹 | 紫青、玻璃、故障 | 霓虹、全息、雨夜 |
| `seaside` | 海盐清风 | 蓝白、通透、夏日 | 海、盐、白衬衫 |
| `winter-warm` | 冬日暖房 | 米白、毛绒、暖光 | 雪、毯子、热可可 |
| `paw-orange` | 奶油橙爪 | 白毛狗 jio、粉色肉垫、橙色软垫 | 橙、奶油、肉垫 |
| `paw-blue` | 云朵蓝爪 | 蓝白软垫、云朵、粉色肉垫 | 蓝、云、肉垫 |

每套预设包含：令牌、字体搭配、背景/纹理、按钮与气泡默认皮肤、动效建议、示例素材（占位）。演示站可一键切换；template 默认 `paw-orange`。

## 7. 布局预设

| ID | 布局 | 适合 |
| --- | --- | --- |
| `dashboard` | 单页仪表盘：Hero + 聊天主区 + 右侧信息栏 | 日常高频使用 |
| `magazine` | 杂志式：大图 Hero + 分栏内容 + 模块卡片 | 展示型、视觉强 |
| `chat-first` | 聊天优先：全屏对话 + 可收起侧栏 | 重陪伴 |
| `scrapbook` | 手帐拼贴：不规则卡片、贴纸、胶带 | 记录型、可爱风 |
| `minimal` | 极简：单列、留白、弱装饰 | 成熟/清冷角色 |

布局预设只决定区域与默认模块排布，运营仍可逐模块调整。

## 8. 动态背景与氛围

| 类型 | 实现 | 注意 |
| --- | --- | --- |
| 静态图 | `<picture>` + `srcset` | 首屏预加载，移动端单独裁切 |
| 视频 | `<video muted loop playsinline>` | ≤ 8MB，首帧占位，低端机/省流关闭 |
| 渐变网格 | CSS + 动画 | 性能最好，适合极简 |
| 粒子 | Canvas/WebGL（樱/雪/雨/星） | 密度可配，页面不可见时暂停 |
| 视差 | transform + scroll | 尊重 reduced-motion |
| 昼夜/天气 | 按时间/天气切换背景与色调 | 需客户授权定位；否则用站点时区 |
| 光标特效 | CSS/Canvas 拖尾 | 移动端不启用 |

## 9. 素材流水线

```bash
# 1. 新建订单
npm run order:new -- --id DS-20261201-0001 --preset sakura-night --modules chat,social-feed,games

# 2. 放入原始素材后校验
npm run order:validate -- DS-20261201-0001
#   - 检查必需槽位、尺寸、格式、透明通道、文件大小
#   - 检查字体/素材授权字段
#   - 输出缺失/超限报告

# 3. 生成优化变体
npm run assets:build -- DS-20261201-0001
#   - SVG: svgo
#   - 位图: AVIF/WebP/PNG 多尺寸，保留原图
#   - 生成 blurhash、主色、尺寸、哈希
#   - 九宫格切片参数校验
#   - 音频响度归一/转码（可选）

# 4. 本地预览
npm run order:dev -- DS-20261201-0001 --theme sakura-night

# 5. 构建 & 打包
npm run order:build -- DS-20261201-0001
npm run order:package -- DS-20261201-0001
#   dist/ + assets/ + config + README + checksums.txt
```

### 校验规则

- 必需槽位缺失 → **构建失败**（不允许静默丑陋）。
- 非必需缺失 → 使用主题回退，报告 warning。
- Logo/图标优先 SVG；位图透明区域检查。
- 背景图长边 < 1600px → warning；> 8MB → 自动压缩并提示。
- 字体文件必须带授权说明；否则拒绝打包。
- 所有图片必须有 `alt`（装饰图可标 `decorative: true`）。

## 10. 视觉验收

1. **主题画廊**：`template` 提供 `/themes`，一次看全 10 套预设与组件状态。
2. **组件状态页**：按钮/输入/卡片/弹窗/气泡的 default/hover/active/disabled/loading/error。
3. **响应式截图**：360 / 768 / 1280 / 1920 四个宽度，Playwright 截图对比。
4. **对比度检查**：构建期跑 token 对比度；CI 阻断不达标。
5. **真实内容检查**：用最长角色名、最长消息、空数据、超长 Feed 标题测试换行与溢出。
6. **性能检查**：Lighthouse（移动端）≥ 85；LCP < 2.5s；背景视频不拖慢首屏。
7. **客户验收**：预览链接 + 素材替换清单 + 2 轮修改。

## 11. 定制档位与交付物

| 档位 | 内容 | 交付物 |
| --- | --- | --- |
| 标准主题 | 从 10 套预设选 1，换站名/Logo/背景 | 配置 + 素材包 |
| 主题微调 | 预设基础上改色/字体/圆角/气泡/图标 | tokens + 素材清单 |
| 全定制视觉 | 专属插画、图标套件、组件九宫格、动效、BGM | 完整资产包 + 设计说明 |
| 模块定制 | 新模块/新玩法/AI 工具 | 订单私有模块 + 测试 |
| 品牌联名 | 双人/多角色主题、联名活动页 | 多主题 + 活动配置 |

## 12. 素材交付规范（给客户/设计的清单）

- 背景：横版 2560×1440、竖版 1080×1920；避免重要内容贴边（安全区 10%）。
- Logo：SVG + 512px PNG；提供横版/方形/单色三个版本。
- 图标：统一 24×24 网格、2px 描边、`currentColor`；提供 SVG 源文件。
- 立绘：透明背景，半身 1200×1600、全身 1600×2400；表情差分同名序号。
- 组件皮肤：九宫格切片留足边距，避免拉伸变形；提供 2x 图。
- 音频：MP3/OGG，BGM ≤ 8MB，音效 ≤ 200KB；标注循环点与音量。
- 字体：仅商用授权字体，附授权截图/链接；否则使用系统字体。
- 所有素材附来源与授权说明；AI 生成图需标注工具与日期。
