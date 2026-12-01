# 05 · 订单交付流程

## 1. 订单生命周期

```text
咨询 → 报价 → 付款 → 建档 → 素材/资料收集 → 配置与制作
     → 预览 → 修改（≤2 轮）→ 验收 → 上线 → 交付 → 维护/续费
```

| 状态 | 含义 | 进入下一状态的条件 |
| --- | --- | --- |
| `inquiry` | 咨询/需求梳理 | 确认套餐与范围 |
| `quoted` | 已报价 | 客户确认报价 |
| `paid` | 已付款 | 到账 |
| `draft` | 已建档 | 订单目录/租户创建完成 |
| `collecting` | 收集资料 | 角色卡、素材、域名、授权确认齐全 |
| `building` | 制作中 | 配置/素材/模块完成 |
| `preview` | 预览中 | 预览链接可访问 |
| `revision` | 修改中 | 客户反馈清单 |
| `accepted` | 已验收 | 客户书面确认 |
| `deployed` | 已上线 | 域名/HTTPS/备份/监控就绪 |
| `maintaining` | 维护期 | 订阅/保修期内 |
| `archived` | 归档 | 到期未续费/买断交付完成 |
| `refunded` | 已退款 | 按合同执行 |

状态与订单号写入 `order.json` 和后台 `orders` 表；两边以订单号关联。

## 2. 订单目录规范

```text
business/orders/DS-20261201-0001/
├─ order.json                 # 订单元数据（机器可读）
├─ site.config.ts             # 站点组合（模块、布局、主题）
├─ theme/
│  └─ tokens.json             # 主题覆盖（只写差异）
├─ content/
│  ├─ identity.json           # 使用者、角色、欢迎语（订单配置，非 AI 生成）
│  ├─ character.json          # 角色卡（公开部分；隐私字段可放后端）
│  ├─ user-persona.json       # 站主人设（可选）
│  ├─ anniversaries.json
│  ├─ faq.json
│  └─ pages/*.json            # 自定义文案
├─ assets/
│  ├─ manifest.json
│  └─ ...                     # 原图/音频/字体（不直接进构建）
├─ modules/                   # 该订单私有模块（可选）
│  └─ my-module/
├─ docs/
│  ├─ brief.md                # 需求与验收标准
│  ├─ handover.md             # 交付说明
│  └─ changelog.md
└─ .env.example               # 仅非敏感默认值；密钥不落库
```

### 2.1 `order.json`

```json
{
  "schemaVersion": 1,
  "orderNo": "DS-20261201-0001",
  "status": "building",
  "customer": {
    "displayName": "光",
    "contact": "customer@example.com"
  },
  "site": {
    "slug": "hikari",
    "name": "光之间",
    "domain": "hikari.example.com",
    "locale": "zh-CN",
    "timezone": "Asia/Shanghai"
  },
  "plan": "theme-plus",
  "modules": ["chat", "character-profile", "memory", "social-feed", "games", "diary", "anniversary"],
  "features": {
    "guestAccess": false,
    "push": true,
    "analytics": true
  },
  "ai": {
    "provider": "site-default",
    "byok": false,
    "monthlyTokenCap": 3000000
  },
  "contentRating": "all-ages",
  "ip": {
    "nonOfficialDisclaimer": true,
    "licenseConfirmed": true,
    "takedownContact": "copyright@example.com"
  },
  "dates": {
    "createdAt": "2026-12-01",
    "dueAt": "2026-12-04",
    "deliveredAt": null
  },
  "delivery": {
    "mode": "hosted",
    "region": "cn",
    "backup": "daily",
    "maintenanceUntil": "2027-12-01"
  }
}
```

> 订单号格式：`DS-YYYYMMDD-NNNN`；同一天递增。`orderNo` 一经生成不可变。

### 2.2 配置原则

- `site.config.ts` 只做**组合与引用**，不写大段内容；内容放 `content/*.json`。
- `theme/tokens.json` 只写与预设的差异。
- 私有模块只能放在订单目录，不能修改 `frontend/baseline` 或 `frontend/modules` 的公共代码；公共改进走独立 PR。
- 密钥（AI Key、RSSHub Token、OAuth Secret）只放部署环境/后台加密字段，**禁止**进入订单目录与前端产物。

## 3. 接单资料清单

### 3.1 角色与关系

- 梦角：姓名、作品/原创、年龄段、身份、外貌、性格、说话风格、口头禅、称呼站主的方式。
- 关系：初始关系、亲密度、是否已交往、是否有其他角色、禁忌话题。
- 世界观：时代/地点/能力/组织/专有名词。
- 站主：昵称、称呼偏好、雷点、喜欢的互动、不能接受的内容。
- 参考对话：3–10 段最能代表角色语气的文本（用于风格校准）。
- 内容分级：全年龄（本业务线不提供 18+ 模式）。

### 3.2 视觉

- 参考图/情绪板（Pinterest、图片包）。
- 背景（横/竖）、Logo、头像、图标、立绘/表情差分、组件皮肤、BGM/音效。
- 字体偏好（必须可商用）。
- 是否要动态背景/粒子/视频。
- 移动端优先级。

### 3.3 内容源

- 平台 + 账号/关键词/标签（微博、B站、X、Pixiv、Lofter、YouTube、RSS）。
- 是否需要翻译/摘要。
- 单平台还是聚合。
- 版权/抓取授权确认。

### 3.4 交付

- 域名（自有/代购）、部署地区、是否备案。
- 访问范围（仅自己/邀请/公开只读）。
- 是否需要后台、推送、PWA。
- 维护期与续费方式。

## 4. 生产脚本

所有脚本放在 `business/scripts/`，通过根 `package.json` 暴露：

```bash
# 新建订单（交互式或参数）
npm run order:new -- --id DS-20261201-0001 --preset sakura-night \
  --modules chat,character-profile,memory,social-feed,games,diary,anniversary

# 校验订单（配置、模块兼容、素材、授权字段、隐私扫描）
npm run order:validate -- DS-20261201-0001

# 本地开发（mock 或连本地 API）
npm run order:dev -- DS-20261201-0001
npm run order:dev -- DS-20261201-0001 --api http://localhost:8080

# 构建静态产物
npm run order:build -- DS-20261201-0001 --env preview

# 打包交付（dist + 素材 + 配置 + 文档 + 校验和）
npm run order:package -- DS-20261201-0001

# 部署（调用部署脚本/平台 API）
npm run order:deploy -- DS-20261201-0001 --env prod

# 全部订单健康检查
npm run orders:check
```

### 校验内容

- `site.config.ts` 通过 Zod；模块 ID 存在且版本兼容。
- 模块配置通过各自 schema；私有模块有 manifest 与测试。
- 必需素材槽位齐全；尺寸/格式/大小/授权字段合规。
- 无密钥、无 `TODO`、无本地绝对路径、无未授权字体。
- 文案长度/空状态/错误态检查。
- 构建产物不包含 `.env`、源素材、订单隐私字段。

## 5. 预览与验收

### 5.1 预览环境

- `https://preview-{orderNo}.dreamsite.app`，`noindex` + Basic Auth。
- 独立租户/数据库或脱敏数据；**不要**连生产库。
- 支持 `?theme=` 切换主题供客户选择；生产禁用。
- 客户可在预览里试聊（有额度限制），但不要录入真实隐私。

### 5.2 修改轮次

- 标准套餐含 2 轮修改；每轮客户提交**书面清单**（截图 + 期望）。
- 超出范围（新增模块/重做视觉）走变更单，重新报价。
- 所有修改记录到 `docs/changelog.md`。

### 5.3 验收清单

**视觉**

- [ ] 桌面/移动/平板三端布局正常
- [ ] 明暗模式、主题切换正常
- [ ] 背景/Logo/图标/组件皮肤全部生效
- [ ] 长文本、空数据、加载、错误状态正常
- [ ] 对比度、焦点态、键盘操作正常

**对话**

- [ ] 角色语气符合参考样本
- [ ] 称呼/关系/禁忌正确
- [ ] 记忆能记住关键事实，且可查看/删除
- [ ] 流式输出、重说、分支、中断正常
- [ ] 超时/额度/错误有友好提示
- [ ] 安全边界与免责声明就位

**动态**

- [ ] 所有源可抓取，条目完整
- [ ] 去重、时间排序、未读、收藏正常
- [ ] 图片代理/外链/翻译/摘要正常
- [ ] 源失效有提示，不白屏

**模块**

- [ ] 开关生效，布局不塌
- [ ] 模块独立错误不影响其他模块
- [ ] 数据可导出/删除
- [ ] AI 工具（如有）需确认才产生副作用

**系统**

- [ ] 登录/邀请/访客权限正确
- [ ] 域名/HTTPS/分享卡正常
- [ ] 备份、监控、告警已配置
- [ ] 隐私政策/非官方声明/版权下架入口就位
- [ ] Lighthouse 移动端 ≥ 85，LCP < 2.5s

## 6. 上线与交付

### 6.1 上线前

1. 生产环境变量/密钥配置完成（AI Key、数据库、存储、邮件）。
2. 数据库迁移执行并验证；种子数据（角色卡/Feed 源）导入。
3. 域名解析、证书签发、`www`/裸域跳转、HSTS。
4. 备份任务、监控、告警、日志保留。
5. 关闭预览的 `noindex` 例外，确认搜索引擎策略。
6. 试运行 24h（内部账号），检查成本与错误。

### 6.2 交付物

- 站点访问地址 + 管理后台地址 + 账号。
- 订单 README：主题/模块/素材说明、如何换图、如何开关模块、额度与续费。
- 素材源文件包（如合同包含）。
- 数据导出说明（JSON/Markdown/媒体）。
- 维护范围/SLA/联系方式/版权下架流程。
- 若买断：代码仓库访问、构建说明、部署手册、许可证。

### 6.3 售后

| 项 | 标准 |
| --- | --- |
| Bug 修复 | 交付后 30 天内免费 |
| 内容更新 | 按次/按月 |
| 模型/主机成本 | 客户承担或含在订阅 |
| 数据备份 | 每日，保留 30 天 |
| 紧急故障 | 4 小时内响应（工作时间） |
| 版权投诉 | 24–72 小时内临时下线 |

## 7. 套餐与报价（建议）

| 套餐 | 内容 | 适合 |
| --- | --- | --- |
| 轻量版 | 预设主题 + 聊天 + 动态 + 1 个小游戏 | 首次尝试 |
| 标准版 | 主题微调 + 聊天/记忆 + 动态 + 2 个模块 + 后台 | 大多数客户 |
| 主题定制版 | 全定制视觉 + Logo/图标/组件皮肤 + 动态背景 | 视觉要求高 |
| 陪伴版 | 标准版 + 语音/日记/纪念日/主动消息 + 推送 | 长期使用 |
| 全定制 | 专属模块/剧情/联名 + 私有部署 | 高预算/团体 |

增值项：加急、额外修改轮、额外模块、语音音色、AI 绘图额度、数据迁移、独立域名/备案代办、买断源码。

> 报价必须写清：包含的模块、修改轮次、模型额度、维护期、素材版权责任与内容分级。

## 8. 交付风险控制

| 风险 | 控制 |
| --- | --- |
| 客户素材不全/质量差 | 下单即发素材清单；缺失用预设回退；预览前锁定 |
| 需求蔓延 | 合同列明模块与轮次；变更单 |
| 角色 OOC | 参考对话 + 验收测试集 + 可调角色卡 |
| 平台抓取失效 | 多源回退 + 手动导入 + 健康告警 |
| 模型涨价/限流 | 多 provider + 配额 + BYOK |
| 版权投诉 | 授权确认 + 非官方声明 + 下架流程 |
| 数据泄露 | 租户隔离 + 最小权限 + 审计 + 加密 |
| 内容分级越界 | 全年龄基线、审核与举报；不接 18+ 需求 |
