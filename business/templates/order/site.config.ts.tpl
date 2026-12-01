import { defineSite } from '@dreamsite/baseline/config';
import identity from './content/identity.json';

export default defineSite({
  schemaVersion: 1,
  site: {
    slug: '{{SITE_SLUG}}',
    name: '{{SITE_NAME}}',
    tagline: 'PRIVATE DREAM SPACE',
    locale: 'zh-CN',
    timezone: 'Asia/Shanghai',
    visibility: 'private',
    footerNote: '',
    disclaimer: '非官方同人作品，与版权方无关。',
  },
  identity,
  theme: {
    preset: '{{THEME_PRESET}}',
    mode: 'auto',
    tokens: {},
  },
  hero: {
    eyebrow: 'YOUR PRIVATE DREAM SPACE',
    title: '{{USER_DISPLAY}}，',
    highlight: '欢迎来到 {{SITE_NAME}}。',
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
{{MODULE_ENTRIES}}
  ],
  navigation: [],
  features: {
    demo: false,
    analytics: true,
  },
});
