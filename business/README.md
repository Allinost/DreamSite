# Business · 订单定制

`business/` 是按订单号隔离的定制业务目录。每个订单拥有独立的配置、主题覆盖、内容、素材与（可选的）私有模块。

## 目录

```text
business/
├─ orders/
│  └─ DS-20261201-0001/
│     ├─ order.json          # 订单元数据
│     ├─ site.config.ts      # 站点组合
│     ├─ theme/tokens.json   # 主题覆盖
│     ├─ content/            # identity.json（使用者/角色/欢迎语）+ 角色卡等
│     ├─ assets/             # 素材与 manifest
│     ├─ modules/            # 订单私有模块（可选）
│     ├─ docs/brief.md       # 需求简报
│     └─ README.md           # 交付说明
├─ templates/order/          # 新建订单模板
└─ scripts/                  # 订单 CLI
```

## 已实现

```bash
# 新建订单（默认生成 chat + social-feed + games）
npm run order:new -- --id DS-20261201-0002 --slug hikari-2 --name 光之间

# 指定主题、使用者、角色与模块
npm run order:new -- \
  --id DS-20261201-0003 \
  --slug hikari-3 \
  --name 光之间 \
  --user 光 \
  --user-initial 光 \
  --character 月见澪 \
  --initial 澪 \
  --welcome "光，你来了。" \
  --preset sakura-night \
  --modules chat,social-feed,games

# 使用者 / 角色 / 欢迎语会写入 content/identity.json，
# 下单后由运营修改，不需要 AI 生成。

# 校验单个订单
npm run order:validate -- DS-20261201-0001

# 列出所有订单与风险标记
npm run orders:check
```

校验内容：

- 必需文件是否齐全。
- `order.json` 是否合法、订单号是否与目录一致。
- 模块是否同时出现在 `order.json` 与 `site.config.ts`。
- 素材授权、角色参考对话、隐私与 18+ 标记的警告。
- 配置/订单文件中是否误放疑似密钥。

## 尚未实现

- `order:dev` / `order:build` / `order:package`：按订单生成 Vite 构建产物。
- 订单预览环境与自动部署。
- 可视化配置台。
- 素材流水线（压缩、AVIF/WebP、九宫格、blurhash）。
- 订单私有模块的自动注册。

这些在 `docs/05-delivery.md` 与 `docs/06-roadmap.md` 中规划。

## 原则

- 订单目录只做组合与覆盖，不复制基座代码。
- 私有模块只能放在 `orders/<id>/modules`，公共改进另开 PR。
- 密钥、Cookie、AI Key 不进入订单目录，只放部署环境或后台加密字段。
- 每个订单一份 `order.json`，状态与后台订单表以订单号关联。
