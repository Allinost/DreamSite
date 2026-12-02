import { defineSite } from '@dreamsite/baseline/config';
import identity from './content/identity.json';

const dogFeed = [
  {
    id: 'paw-feed-1',
    platform: '软垫',
    author: '狗狗女王',
    title: '今天九只 jiojio 的排班表',
    excerpt: '一号 jio 负责门口迎接，二号 jio 负责叼拖鞋，三号 jio 负责把兔兔的拖鞋藏起来。',
    time: '刚刚',
    tag: '日常',
    unread: true,
  },
  {
    id: 'paw-feed-2',
    platform: 'jiojio',
    author: '兔兔',
    title: '给女王梳毛的第七天',
    excerpt: '白色毛茸茸越梳越蓬松，立耳妙脆角今天的角度也很完美。',
    time: '1 小时前',
    tag: '记录',
    unread: true,
  },
  {
    id: 'paw-feed-3',
    platform: 'RSS',
    author: '汪汪狗狗屋公告',
    title: '狗堡温度已调到 26°C',
    excerpt: '九只小狗已经就位，粉色肉垫消毒完毕。请兔兔放心躺下。',
    time: '今天',
    tag: '公告',
    unread: false,
  },
  {
    id: 'paw-feed-4',
    platform: '软垫',
    author: '狗狗女王',
    title: '立耳妙脆角的保养秘诀',
    excerpt: '每天晒十分钟太阳，再让兔兔轻轻揉一揉耳根。不要揉太久，女王会害羞。',
    time: '昨天',
    tag: '护理',
    unread: false,
  },
  {
    id: 'paw-feed-5',
    platform: 'jiojio',
    author: '九只 jiojio',
    title: '集体伸 jio 练习',
    excerpt: '一到下午三点，九只 jiojio 就会自动从狗堡边缘伸出来。',
    time: '2 天前',
    tag: 'jiojio',
    unread: false,
  },
];

export const siteConfig = defineSite({
  schemaVersion: 1,
  site: {
    slug: 'wang-palace-demo',
    name: '汪汪狗狗屋',
    tagline: 'A SOFT PAW CASTLE',
    locale: 'zh-CN',
    timezone: 'Asia/Shanghai',
    visibility: 'unlisted',
    footerNote:
      '这是一个用于展示 DreamSite 能力的虚构站点。狗狗女王、兔兔与九只 jiojio 均为演示角色。',
    disclaimer: '非官方同人演示 · 所有角色均为虚构 · 与任何版权方无关。',
  },
  identity,
  theme: {
    preset: 'paw-orange',
    mode: 'light',
    tokens: {},
  },
  hero: {
    eyebrow: 'FOR THE BREAD BUNNY',
    title: '兔兔，',
    highlight: '欢迎回到狗狗女王的狗堡。',
    subtitle:
      '九只小狗 jiojio 已经排好队，白色毛茸茸的狗狗女王正等你来摸头。这里没有 KPI，只有狗堡、肉垫和今天想怎么玩。',
    primaryCta: { label: '玩一局击 jio', href: '/whack-jio' },
    secondaryCta: { label: '看看模块', href: '/modules' },
    stats: [
      { label: '主题预设', value: '10 套' },
      { label: '可插拔模块', value: '50+' },
      { label: '狗堡面积', value: '∞' },
    ],
  },
  layout: {
    preset: 'grid',
    regions: {
      grid: ['chat', 'whack-jio', 'flip-calendar', 'social-feed'],
    },
  },
  modules: [
    {
      id: 'chat',
      enabled: true,
      slot: 'grid',
      order: 10,
      size: 'lg',
      config: {
        // 角色、使用人、欢迎语来自 content/identity.json（订单配置）
        disclaimer: 'AI 角色扮演内容为虚构创作，请勿作为现实建议；你的对话不会被用于训练。',
      },
    },
    {
      id: 'flip-calendar',
      enabled: true,
      slot: 'grid',
      order: 20,
      size: 'sm',
      config: {
        title: '九只 jiojio 的日历',
        eyebrow: 'JIOJIO CALENDAR',
        weekStartsOn: 'monday',
        footer: '狗堡恒温，jiojio 随时待命。',
        events: [
          { date: '2026-12-05', label: '九只 jiojio 的洗脚日', tone: 'accent' },
          { date: '2026-12-12', label: '狗狗女王的下午茶', tone: 'brand' },
          { date: '2026-12-20', label: '和兔兔的狗堡纪念日', tone: 'accent' },
          { date: '2026-12-25', label: '圣诞 jiojio 派对', tone: 'brand' },
        ],
      },
    },
    {
      id: 'whack-jio',
      enabled: true,
      slot: 'grid',
      order: 30,
      size: 'md',
      config: {
        title: '击 jio',
        eyebrow: 'WHACK A JIO',
        subtitle: '九只小狗在狗堡的软垫缝里钻来钻去，jiojio 会从不同位置伸出来。',
        roundSeconds: 30,
        activeEmoji: '🐾',
        footer: '16 处 jio 洞，打中得分；打空会吓到旁边的小狗。',
      },
    },
    {
      id: 'api-quota',
      enabled: true,
      slot: 'grid',
      order: 50,
      size: 'full',
      config: {
        title: 'New API 余量',
        eyebrow: 'API BALANCE',
        refreshSeconds: 60,
        lowThreshold: 5,
        historyDays: 7,
        showTrend: true,
        footer: '数据来自 New API，按当前站点的 AI 凭证查询。',
      },
    },
    {
      id: 'social-feed',
      enabled: true,
      slot: 'grid',
      order: 40,
      size: 'md',
      config: {
        mode: 'aggregate',
        platforms: ['软垫', 'jiojio', 'RSS'],
        singlePlatform: '软垫',
        pageSize: 5,
        digest: '今天有 2 条新动态。九只 jiojio 的排班表已经贴出来了，兔兔记得去看。',
        items: dogFeed,
      },
    },
  ],
  navigation: [
    { label: '我的站点', href: '/sites', order: 80 },
    { label: '模块', href: '/modules', order: 100 },
    { label: '主题', href: '/themes', order: 110 },
    { label: '开始定制', href: '/start', order: 120 },
    { label: '管理', href: '/manage', order: 130 },
  ],
  features: {
    demo: true,
    analytics: false,
  },
  seo: {
    title: '汪汪狗狗屋 · 狗狗女王的狗堡',
    description:
      '白色毛茸茸的狗狗女王、九只小狗 jiojio 与兔兔的狗堡。AI 对话、击 jio 游戏、翻页日历与可插拔模块。',
  },
});
