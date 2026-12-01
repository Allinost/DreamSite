# 02 · 模块体系与模块目录

## 1. 模块设计原则

1. **一个模块 = 一个可独立开关的情感场景**，不是一组零散按钮。
2. **模块自带 manifest**：元信息、配置 schema、槽位、权限、数据集合、AI 工具声明全部内聚。
3. **模块不直接连数据库/不直接读全局配置**：只通过 `ModuleProps`（站点、配置、API 客户端、AI 工具）工作。
4. **模块失败不拖垮站点**：每个模块独立错误边界、骨架屏与降级 UI。
5. **数据可带走**：模块必须声明导出/删除策略；卸载默认保留数据 30 天，客户可导出。
6. **AI 可感知模块**：模块可注册「角色能调用的工具」，让梦角真正参与功能，而不是功能旁边挂一个聊天框。

## 2. 模块契约

```ts
// frontend/modules/diary/manifest.ts
import { lazy } from 'react';
import { z } from 'zod';
import type { DreamModule } from '@dreamsite/baseline/core';

const DiaryModule = lazy(() =>
  import('./DiaryModule').then((m) => ({ default: m.DiaryModule })),
);

export const configSchema = z.object({
  allowCharacterComments: z.boolean().default(true),
  reminderAt: z.string().regex(/^\d{2}:\d{2}$/).optional(),
  theme: z.enum(['paper', 'night', 'minimal']).default('paper'),
});

export const diaryModule: DreamModule = {
  manifest: {
    id: 'diary',
    name: '双人日记',
    version: '1.0.0',
    apiVersion: 1,
    minBaseline: '>=0.1.0',
    category: 'record',
    description: '写下今天，梦角会读、会回应，也可以留下他的日记。',
    icon: 'notebook',
    slots: ['main', 'aside'],
    sizes: ['md', 'lg'],
    routes: [{ path: '/diary', element: 'page' }],
    nav: { label: '日记', icon: 'notebook', order: 30 },
    capabilities: ['ai:chat', 'storage:site'],
    permissions: ['data:diary'],
    configSchema,
    defaultConfig: configSchema.parse({}),
    data: {
      collections: ['entries', 'comments'],
      exportable: true,
      deleteOnUninstall: false,
    },
    aiTools: [
      {
        name: 'diary.read_today',
        description: '读取站主今天的日记，用于对话中自然提及。',
        sideEffect: false,
      },
      {
        name: 'diary.write_entry',
        description: '以梦角视角写一篇日记。需要站主确认后才会保存。',
        sideEffect: true,
        requiresConfirmation: true,
      },
    ],
  },
  Component: DiaryModule,
  Settings: lazy(() =>
    import('./DiarySettings').then((m) => ({ default: m.DiarySettings })),
  ),
};
```

> `Component` / `Settings` 允许普通组件或 `React.lazy` 组件；模块宿主统一套错误边界与 Suspense。

### 2.1 契约字段说明

| 字段 | 作用 |
| --- | --- |
| `id` | 全局唯一，数据库/路由/工具命名空间都基于它 |
| `apiVersion` | 契约大版本；不兼容时构建直接失败 |
| `minBaseline` | 基座最低版本，防止模块用不存在的 API |
| `category` | 演示站分类、后台分组、推荐套餐 |
| `slots` / `sizes` | 允许出现的布局区域与尺寸 |
| `routes` / `nav` | 独立页面与导航入口；也可只作为首页卡片 |
| `capabilities` | 需要基座/后端提供的能力，如 `ai:chat`、`feed:read` |
| `permissions` | 数据/设备权限，构建期声明，运行期校验 |
| `configSchema` | 订单配置校验；导出 JSON Schema 给 Go 校验 |
| `data` | 数据集合、导出、卸载策略 |
| `aiTools` | 暴露给角色的工具；副作用工具必须二次确认 |

## 3. 模块目录

优先级：**P0** = MVP 必须；**P1** = 第二批（首个正式订单前后）；**P2** = 增值/后续。

依赖列：`FE` 仅前端；`AI` New API / 大模型 / Embedding；`FEED` 消息源；`MEDIA` 对象存储；`TTS` 外部语音容器；`IMG` ComfyUI（暂缓）；`DB` 持久化。

### A. 陪伴对话（核心）

| ID | 模块 | 说明 | 优先级 | 依赖 |
| --- | --- | --- | --- | --- |
| `chat-companion` | AI 角色对话 | 以梦角身份流式对话；分支、重说、编辑、语音输入/输出、场景与时间感知 | P0 | AI, DB |
| `character-profile` | 角色档案 | 角色卡、立绘、称呼、关系、口头禅、禁忌、状态（心情/好感度） | P0 | DB, MEDIA |
| `memory` | 记忆与时间线 | 长期记忆摘要、事实卡、事件、置顶、可查看/编辑/删除/重建 | P0 | AI, DB |
| `relationship-state` | 关系状态 | 好感度/信任/占有欲/羁绊等级，随互动变化并解锁内容 | P1 | DB |
| `lorebook` | 世界书 | 世界观、人物关系、地点、事件、专有名词；关键词/向量检索注入 | P1 | AI, DB |
| `proactive-message` | 主动消息 | 早安晚安、久未上线、纪念日、天气变化、随机关心；站内/邮件/推送 | P1 | AI, DB, 推送 |
| `character-diary` | 角色日记/动态 | 梦角自动写日记、发「朋友圈」，可点赞/评论；也可由站主触发 | P1 | AI, DB |
| `story-mode` | 剧情模式 | 章节、场景、选择分支、多结局；与记忆/好感度联动 | P1 | AI, DB |
| `voice-message` | 角色语音 | TTS 语音消息、音色选择、语速/情绪；聊天中自动朗读 | P2 | TTS, MEDIA |
| `voice-call` | 虚拟来电 | 定时/触发式语音通话，脚本+实时 TTS；通话记录转文字 | P2 | TTS, ASR |
| `live2d` | 动态形象 | Live2D/序列帧立绘、待机、表情、触摸反馈、口型同步 | P2 | MEDIA, FE |
| `asmr-radio` | 陪伴电台 | 角色 ASMR/白噪音/电台节目，定时播放、睡眠定时关闭 | P2 | MEDIA |

### B. 内容聚合

| ID | 模块 | 说明 | 优先级 | 依赖 |
| --- | --- | --- | --- | --- |
| `social-feed` | 社媒动态 | 多平台聚合或单平台；微博/B站/X/Pixiv/Lofter/YouTube/RSS；未读、收藏、筛选 | P0 | FEED, DB |
| `rss-reader` | RSS 阅读器 | 通用 RSS/Atom/JSON Feed 订阅、分组、已读、星标、全文抓取 | P1 | FEED, DB |
| `feed-digest` | 今日简报 | AI 汇总/翻译/情绪分析/角色相关性排序，生成「今日份 TA」 | P1 | FEED, AI |
| `gallery` | 画廊/图集 | 角色图、同人图、官方图、谷子照；标签、灯箱、收藏、来源标注 | P1 | MEDIA, DB |
| `music` | 音乐/歌单 | 角色主题曲、BGM、歌单、歌词、播放器；可作站点背景音乐 | P1 | MEDIA |
| `release-calendar` | 追更日历 | 番剧/漫画/小说/游戏活动/直播日程；倒计时与提醒 | P1 | DB |
| `official-news` | 官方公告 | 官网/官推/公告页更新聚合，与同人动态区分 | P1 | FEED |
| `video-theater` | 视频放映厅 | 角色相关视频/直播回放/弹幕；外部嵌入或自托管 | P2 | MEDIA |
| `trend-monitor` | 热度监控 | 角色 tag 热搜/趋势/同人产出量，生成周报 | P2 | FEED, AI |
| `bookmark` | 收藏夹 | 跨模块收藏、标签、稍后读、导出 | P2 | DB |

### C. 互动娱乐

| ID | 模块 | 说明 | 优先级 | 依赖 |
| --- | --- | --- | --- | --- |
| `mini-games` | 小游戏合集 | 猜拳、翻牌记忆、2048、拼图、钓鱼、扫雷等；可配置每日次数与奖励 | P0 | FE, DB |
| `text-adventure` | 文字冒险 | 选择分支、骰子、跑团、AI 即兴剧情；支持存档与回溯 | P1 | AI, DB |
| `quiz` | 默契问答 | 关于角色/作品的题库、默契值、错题回顾；可 AI 出题 | P1 | AI, DB |
| `fortune` | 抽签/塔罗/运势 | 每日一签、塔罗牌、角色解读、分享卡；强氛围模块 | P1 | AI, DB |
| `visual-novel` | 视觉小说 | 立绘+背景+对话+分支，脚本化剧情；适合纪念日专属内容 | P2 | FE, MEDIA |
| `raising` | 养成 | 喂食、洗澡、换装、房间布置、心情照顾；与好感度联动 | P2 | DB, MEDIA |
| `gacha` | 抽卡/扭蛋 | 角色卡、贴纸、语音、背景；保底与每日免费次数 | P2 | DB |
| `board-game` | 桌游/棋牌 | 五子棋、象棋、UNO、你画我猜；AI 作为对手/裁判 | P2 | AI, DB |
| `rhythm` | 音游 | 角色主题曲节奏点击，分数与解锁 | P2 | MEDIA, FE |
| `pet-room` | 宠物/房间 | 桌面宠物、房间摆件、互动点击反馈 | P2 | FE, MEDIA |
| `achievements` | 成就徽章 | 对话/签到/游戏/纪念日成就，徽章墙与分享 | P2 | DB |
| `events-quests` | 活动与任务 | 节日限时活动、每日任务、限定剧情、兑换商店 | P2 | DB |

### D. 记录与纪念

| ID | 模块 | 说明 | 优先级 | 依赖 |
| --- | --- | --- | --- | --- |
| `diary` | 双人日记 | 站主写、梦角读并回应；角色也可写；支持图片、心情、天气 | P1 | AI, DB |
| `mood-checkin` | 心情打卡 | 每日心情、情绪曲线、树洞；AI 温和回应（非医疗） | P1 | AI, DB |
| `anniversary` | 纪念日 | 相识/第一次对话/生日/告白日；倒计时、当天专属开场与礼物 | P1 | DB |
| `time-capsule` | 时光胶囊 | 写给未来/过去的信，指定日期解锁；周年回顾 | P1 | DB |
| `photo-album` | 相册/回忆墙 | 双人合照、截图、票根；时间轴、标签、AI 配文 | P1 | MEDIA, DB |
| `weather-companion` | 天气关怀 | 按站主所在地天气生成关心语、穿搭建议、雨伞提醒 | P1 | AI, 天气 API |
| `wishlist` | 愿望清单 | 想一起做的事、想去的地方；完成打卡与回忆 | P2 | DB |
| `habit` | 习惯打卡 | 早睡、喝水、学习；角色监督与鼓励 | P2 | DB |
| `letters` | 信件/明信片 | 长信、语音信、定时送达；信纸皮肤 | P2 | MEDIA, DB |
| `sleep-companion` | 睡前陪伴 | 晚安故事、呼吸引导、白噪音、睡眠记录 | P2 | TTS, MEDIA |

### E. 创作工具

| ID | 模块 | 说明 | 优先级 | 依赖 |
| --- | --- | --- | --- | --- |
| `character-card-editor` | 设定卡编辑器 | 可视化编辑角色卡/OC 设定，导出 PNG/PDF/JSON；可分享 | P1 | FE |
| `ai-image` | AI 绘图 | 双人合照、场景图、头像、换装；队列、配额、内容审核 | P2 | IMG, MEDIA |
| `caption-generator` | 文案/名字生成 | 情侣 ID、签名、诗句、纪念日文案、告白台词 | P2 | AI |
| `fic-writer` | 同人文助手 | 大纲、续写、润色、角色语气检查；导出 Markdown | P2 | AI |
| `share-poster` | 海报/票根 | 约会票根、电影票、登机牌、唱片封面等模板化生成 | P2 | FE, MEDIA |
| `chat-card-generator` | 聊天字卡 | 把对话生成「捡手机」风格截图/字卡，适配社媒分享 | P2 | FE |
| `wiki` | 设定百科 | 世界观/角色/地点/事件的 Wiki，支持双向链接与搜索 | P2 | DB |
| `sticker-pack` | 表情包工坊 | 角色表情包、贴纸、GIF，聊天中可直接发送 | P2 | MEDIA, AI |

### F. 装扮与氛围

| ID | 模块 | 说明 | 优先级 | 依赖 |
| --- | --- | --- | --- | --- |
| `theme-switcher` | 主题切换 | 多主题/明暗/季节切换；站主可设默认与访客权限 | P0（基座） | FE |
| `dynamic-background` | 动态背景 | 图片/视频/渐变/粒子（樱、雪、雨、星）/视差/昼夜变化 | P1 | FE, MEDIA |
| `layout-presets` | 布局预设 | 单页仪表盘、杂志式、聊天优先、手帐拼贴 | P0（基座） | FE |
| `cursor-sfx` | 光标与音效 | 自定义光标、点击特效、按钮/消息音效、BGM 开关 | P1 | FE, MEDIA |
| `seasonal-pack` | 节日装扮包 | 圣诞/新年/生日/情人节/周年限定皮肤与装饰 | P1 | FE, MEDIA |
| `opening-loader` | 开场动画 | 加载页、开门动画、每日欢迎语、首次访问引导 | P1 | FE, MEDIA |

### G. 社区与分享（可选）

| ID | 模块 | 说明 | 优先级 | 依赖 |
| --- | --- | --- | --- | --- |
| `share-card` | 分享卡 | 生成带站点视觉的 OG 图/二维码/邀请卡；控制分享范围 | P1 | FE, MEDIA |
| `guestbook` | 留言簿 | 访客留言、站长回复、审核；可只对好友开放 | P2 | DB |
| `cp-bind` | CP 绑定 | 与同好站点互链、互访、联动活动 | P2 | DB |
| `leaderboard` | 排行榜 | 好感度/游戏分数/互动天数；可仅站内 | P2 | DB |
| `submissions` | 同人投稿 | 访客投稿图/文，审核后展示 | P2 | MEDIA, DB |
| `invite` | 邀请码 | 私有站点邀请制访问，控制访客范围 | P2 | DB |

## 4. 平台能力（不是可插拔模块，但必须实现）

| 能力 | 说明 | 阶段 |
| --- | --- | --- |
| 认证与会员 | 站主登录、访客只读、邀请制、角色权限 | P0 |
| 订单与权益 | 订单号、套餐、模块授权、到期/续费 | P0 |
| 内容管理后台 | 改文案、换素材、开关模块、查看用量 | P1 |
| 数据导出/备份 | 对话、日记、记忆、模块数据一键导出 | P0 |
| 内容审核 | 输入/输出审核、年龄门、举报/下架 | P0 |
| 通知 | 邮件、Web Push、定时消息 | P1 |
| 分析 | 访问、对话、模块使用、AI 成本 | P1 |
| SEO/分享 | 标题、描述、OG、站点地图、`noindex` 预览 | P1 |
| PWA | 安装到桌面/手机、离线壳、推送 | P1 |
| 国际化 | 中/日/英，角色语言与 UI 语言分离 | P2 |

## 5. 模块与 AI 的联动（差异化关键）

模块不只是页面卡片，而是梦角可以「感知与行动」的工具。示例：

| 工具 | 所属模块 | 副作用 | 交互 |
| --- | --- | --- | --- |
| `calendar.upcoming` | anniversary | 否 | 对话中自然提到「后天是我们的纪念日」 |
| `diary.read_today` | diary | 否 | 角色读到站主今天的心情 |
| `diary.write_entry` | diary | 是 | 角色提议写日记，站主确认后保存 |
| `feed.today_digest` | social-feed | 否 | 「今天有你喜欢的那位的更新，要看吗？」 |
| `game.start` | mini-games | 是 | 角色邀请玩一局猜拳，结果写入好感度 |
| `memory.remember` | memory | 是 | 角色记住「你不喜欢吃香菜」，可撤销 |
| `letter.schedule` | letters | 是 | 角色写一封明天早上送达的信 |
| `gallery.pick` | gallery | 否 | 角色挑一张「今天的回忆」放在首页 |

规则：

- 只读工具可直接调用；有副作用工具必须**站主确认**，并在 UI 上显示「梦角想记住/想做」。
- 工具参数用 JSON Schema 约束；服务端做权限、配额、内容审核。
- 工具调用结果写入对话的 `tool` 事件，前端可折叠展示。
- 工具注册表按站点模块授权加载；未启用模块的工具不可见。

## 6. 数据归属与生命周期

| 数据 | 存储 | 导出 | 卸载策略 |
| --- | --- | --- | --- |
| 对话/消息 | PostgreSQL（敏感字段加密） | JSON/Markdown | 随站点保留；删除需二次确认 |
| 记忆/事实 | PostgreSQL + pgvector | JSON | 可单独清空/重建 |
| 角色卡/世界书 | PostgreSQL + 文件 | JSON | 随站点 |
| Feed 源/条目 | PostgreSQL + 对象存储 | OPML/JSON | 条目按保留期清理 |
| 轻量模块数据 | `module_records` JSONB | JSON | 默认保留 30 天 |
| 重型模块数据 | 模块专用表（diary/feed 等） | JSON/CSV | 按 manifest 声明 |
| 素材/语音 | 对象存储 | 原文件 | 随站点；CDN 缓存失效 |

实现建议：

- 核心模块用专用表，保证查询与索引。
- 轻量模块统一 `module_records(site_id, module_id, collection, record_id, data jsonb, ...)`，避免每个小模块都加表。
- 每个模块提供 `export(siteId)` / `purge(siteId)` 钩子；后台「删除站点」按顺序执行并留审计。

## 7. 平台消息源支持矩阵

| 平台 | 获取方式 | 稳定性 | 风险/备注 |
| --- | --- | --- | --- |
| 通用 RSS/Atom/JSON Feed | 直连 | 高 | 首选；支持 ETag/Last-Modified |
| YouTube | 官方频道 RSS | 高 | `channel_id` 即可 |
| B站 | RSSHub / 官方接口 | 中 | 动态、视频、直播；注意频率 |
| 微博 | RSSHub（登录态） | 中低 | 反爬强；建议客户自备 Cookie/自建 RSSHub |
| X/Twitter | RSSHub / 官方 API | 中 | 官方 API 收费；登录态易失效 |
| Pixiv | RSSHub（登录 Cookie） | 中 | 作品/收藏/关注；注意 R18 过滤 |
| Lofter | RSSHub | 中 | 标签/作者 |
| 微信公众号 | RSSHub/第三方 | 低 | 不稳定，需客户确认 |
| Telegram | 公开频道预览/RSS | 中 | 仅公开频道 |
| 小红书 | 无稳定公开接口 | 低 | **不建议自动抓取**；可手动收藏 |
| 抖音 | 无稳定公开接口 | 低 | **不建议自动抓取** |
| 米游社/HoYoLAB | RSSHub/官方 | 中 | 按角色/板块 |
| 通用网页 | RSSHub/全文抓取 | 中 | 遵守 robots/ToS，不绕付费墙 |

产品策略：

- `social-feed` 的 `mode` 支持 `aggregate`（聚合）与 `single`（单平台），同一模块两种呈现。
- 客户可填「平台 + 账号/关键词」，后端解析成 RSSHub 路由或官方源；解析失败给明确提示。
- 所有来源标注出处与抓取时间；图片走代理，避免第三方追踪。
- 对高风控平台默认关闭自动抓取，改为「手动导入/浏览器插件」路线。

## 8. 第三方产品参考（功能灵感，不照搬）

| 产品/项目 | 可借鉴点 |
| --- | --- |
| Character.AI | Story Memory、Facts、Pin 记忆、记忆用量可视化 |
| Chattica | 记忆审阅、可编辑/重建、引用来源消息、多模型 BYOK |
| Lovin | 与 OC/梦角的日常、记录与陪伴感 |
| talkmaker | 梦女/OC 角色互动、捡手机文学、剧情创作 |
| Dream Girlfriend | 换装、约会、活动、语音的轻游戏化 |
| 乙女游戏 | 好感度、事件解锁、纪念日、专属剧情 |
| 手帐/打卡类 App | 日记、心情、习惯、时光轴 |
| FreshRSS / Miniflux / RSSHub | 订阅、去重、抓取调度、平台路由 |
| 陪伴类 App | 主动消息、语音、睡前陪伴、成就体系 |

## 9. 暂缓/谨慎的模块

| 模块 | 原因 |
| --- | --- |
| 公开社区/广场 | 审核、运营、合规成本高；先做私站+邀请 |
| 实时多人语音房 | 技术/审核/成本高，非核心 |
| 用户间私信 | 骚扰与未成年人风险 |
| 小红书/抖音自动抓取 | 无稳定接口，封号与合规风险 |
| 角色「真人化」换脸 | 肖像权/深度伪造风险 |
| 无限制 18+ | 支付、主机、地区合规复杂；需单独产品线 |

## 10. MVP 模块组合建议

**首发套餐（P0）**

```text
chat-companion + character-profile + memory(基础)
+ social-feed(聚合/单平台) + mini-games(猜拳/翻牌)
+ theme-switcher + layout-presets
```

**首个正式订单（P0 + 少量 P1）**

```text
上述 + diary + anniversary + gallery + dynamic-background
```

**演示站展示（不要求全部可用）**

```text
P0 全部 + P1 精选（diary / anniversary / fortune / quiz / music / feed-digest）
+ P2 的「概念预览」卡片（标注即将上线）
```

这样既能展示广度，又不会让 MVP 失控。

## 11. 当前已实现（template）

| 模块 | 包 | 说明 |
| --- | --- | --- |
| `chat` | `frontend/modules/src/chat` | mock 流式 + HTTP/New API 双传输 |
| `social-feed` | `frontend/modules/src/social-feed` | 多平台/单平台；支持模板传入自定义 `items` |
| `flip-calendar` | `frontend/modules/src/calendar` | 通用翻页月历 + 事件；配色走 CSS 变量 |
| `api-quota` | `frontend/modules/src/quota` | 显示 New API Key 余量或账户余额、已用、总额、低余额提醒与趋势曲线 |
| `whack-jio` | `frontend/games/src/whack-jio` | 不规则 16 洞击 jio，可全屏；通用游戏组件 |
| `games` | `frontend/games/src/games` | 猜拳等轻量游戏合集 |

通用模块不放模板专属文案；template 通过 `site.config`、`items`、`events` 与 CSS 变量做角色化、配色化。首页网格编辑在 `template/src/pages/TemplateHomePage.tsx`，布局保存在浏览器 localStorage。
