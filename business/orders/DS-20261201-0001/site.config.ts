import { defineSite } from '@dreamsite/baseline/config';
import identity from './content/identity.json';

export default defineSite({
  schemaVersion: 1,
  site: {
    slug: 'hikari',
    name: '光之间',
    tagline: 'PRIVATE DREAM SPACE',
    locale: 'zh-CN',
    timezone: 'Asia/Shanghai',
    visibility: 'private',
    footerNote: '',
    disclaimer: '非官方同人作品，与版权方无关。',
  },
  identity,
  theme: {
    preset: 'sakura-night',
    mode: 'auto',
    tokens: {},
  },
  hero: {
    eyebrow: 'YOUR PRIVATE DREAM SPACE',
    title: '光，',
    highlight: '欢迎来到光之间。',
    subtitle: '',
    primaryCta: { label: '进入空间', href: '/' },
  },
  layout: {
    preset: 'dashboard',
    regions: {
      main: ['chat'],
      aside: ['social-feed'],
    },
  },
  modules: [
    { id: 'chat', enabled: true, slot: 'main', order: 10, size: 'lg', config: {} },
    { id: 'social-feed', enabled: true, slot: 'aside', order: 20, size: 'md', config: {} },
    { id: 'games', enabled: true, slot: 'main', order: 30, size: 'md', config: {} },
  ],
  navigation: [],
  features: {
    demo: false,
    analytics: true,
  },
});
