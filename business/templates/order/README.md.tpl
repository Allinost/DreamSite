# {{ORDER_NO}} · {{SITE_NAME}}

## 订单信息

- 站点 slug：`{{SITE_SLUG}}`
- 主题预设：`{{THEME_PRESET}}`
- 角色：{{CHARACTER_NAME}}
- 创建日期：{{DATE}}

## 交付清单

- [ ] 使用者 / 角色 / 欢迎语已确认（content/identity.json）
- [ ] 角色卡与参考对话已确认
- [ ] 素材齐全（背景 / Logo / 图标 / 立绘 / 字体授权）
- [ ] 主题令牌与布局确认
- [ ] 模块配置确认
- [ ] 动态源可用
- [ ] 移动端 / 明暗模式验收
- [ ] 隐私政策、非官方声明、版权下架入口
- [ ] 备份与监控
- [ ] 客户书面验收

## 本地运行

```bash
npm run order:validate -- {{ORDER_NO}}
npm run order:dev -- {{ORDER_NO}}
```

## 备注

在这里记录需求变更、修改轮次和客户反馈。
