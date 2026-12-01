import type { DeepPartial, ThemePreset, ThemeTokens } from './types';

const serif = "'Noto Serif SC', 'Songti SC', 'STSong', serif";
const sans = "'Noto Sans SC', 'PingFang SC', 'Microsoft YaHei', system-ui, sans-serif";
const hand = "'LXGW WenKai', 'KaiTi', 'STKaiti', cursive";

const base = {
  font: { display: serif, body: sans, hand },
  radius: { sm: '10px', md: '18px', lg: '28px', xl: '40px', pill: '999px' },
  motion: {
    fast: '160ms',
    base: '240ms',
    slow: '480ms',
    ease: 'cubic-bezier(.22,.61,.36,1)',
  },
};

export const themePresets: ThemePreset[] = [
  {
    id: 'sakura-night',
    name: '樱夜',
    description: '深夜庭院、花瓣与一点金色月光。',
    mode: 'dark',
    tokens: {
      ...base,
      color: {
        brand: '#f0a6c0',
        brandSoft: '#f7c9d8',
        bg: '#120e16',
        bgElevated: '#1c1522',
        bgOverlay: '#0a070d',
        text: '#f8eef3',
        textMuted: '#bda6b3',
        textInverse: '#2a1722',
        border: '#3a2936',
        accent: '#e7c27d',
        success: '#8fd3b6',
        warning: '#f0c987',
        danger: '#ef8f9b',
      },
      shadow: {
        card: '0 24px 70px rgba(0, 0, 0, 0.42)',
        glow: '0 0 48px rgba(240, 166, 192, 0.28)',
      },
      background: {
        gradient:
          'radial-gradient(circle at 15% 0%, rgba(240,166,192,.22), transparent 34%), radial-gradient(circle at 85% 10%, rgba(231,194,125,.14), transparent 30%), radial-gradient(circle at 50% 100%, rgba(120,60,110,.18), transparent 45%), #120e16',
        overlay: 'linear-gradient(180deg, rgba(18,14,22,0) 0%, rgba(18,14,22,.7) 100%)',
      },
    },
  },
  {
    id: 'starlit',
    name: '星穹观测',
    description: '冷蓝星图、安静得像凌晨三点的天文台。',
    mode: 'dark',
    tokens: {
      ...base,
      color: {
        brand: '#8fb7ff',
        brandSoft: '#c2d6ff',
        bg: '#080d1a',
        bgElevated: '#101a2e',
        bgOverlay: '#050912',
        text: '#eaf0ff',
        textMuted: '#9aabc9',
        textInverse: '#081326',
        border: '#223350',
        accent: '#d9c37a',
        success: '#7fe0c0',
        warning: '#f2cf82',
        danger: '#ff8f9f',
      },
      shadow: {
        card: '0 24px 70px rgba(0, 0, 0, 0.5)',
        glow: '0 0 48px rgba(143, 183, 255, 0.3)',
      },
      background: {
        gradient:
          'radial-gradient(circle at 75% 0%, rgba(143,183,255,.22), transparent 32%), radial-gradient(circle at 20% 30%, rgba(217,195,122,.1), transparent 26%), linear-gradient(180deg, #080d1a 0%, #0a1120 60%, #080d1a 100%)',
        overlay: 'linear-gradient(180deg, rgba(8,13,26,0) 0%, rgba(8,13,26,.72) 100%)',
      },
    },
  },
  {
    id: 'film-diary',
    name: '复古胶片',
    description: '暖黄纸张、颗粒感与手帐胶带。',
    mode: 'light',
    tokens: {
      ...base,
      color: {
        brand: '#b5673f',
        brandSoft: '#d9a184',
        bg: '#f5efe3',
        bgElevated: '#fffaf0',
        bgOverlay: '#e9dfcc',
        text: '#3b2f26',
        textMuted: '#7d6b5b',
        textInverse: '#fffaf0',
        border: '#ddcfb8',
        accent: '#8b6f3e',
        success: '#6d8b62',
        warning: '#c28a3e',
        danger: '#b85c5c',
      },
      shadow: {
        card: '0 20px 50px rgba(92, 66, 40, 0.16)',
        glow: '0 0 34px rgba(181, 103, 63, 0.18)',
      },
      background: {
        gradient:
          'radial-gradient(circle at 12% 0%, rgba(181,103,63,.12), transparent 30%), radial-gradient(circle at 88% 20%, rgba(139,111,62,.12), transparent 28%), #f5efe3',
        overlay: 'linear-gradient(180deg, rgba(245,239,227,0) 0%, rgba(245,239,227,.6) 100%)',
      },
    },
  },
  {
    id: 'gothic-rose',
    name: '暗黑哥特',
    description: '酒红、蕾丝与烛光下的旧玫瑰窗。',
    mode: 'dark',
    tokens: {
      ...base,
      color: {
        brand: '#c94b63',
        brandSoft: '#e58a9b',
        bg: '#120a0d',
        bgElevated: '#1d1016',
        bgOverlay: '#080406',
        text: '#f5e9ea',
        textMuted: '#b89aa2',
        textInverse: '#1b090e',
        border: '#3b1e27',
        accent: '#c9a227',
        success: '#7fa88b',
        warning: '#d4a24c',
        danger: '#e05263',
      },
      shadow: {
        card: '0 24px 70px rgba(0, 0, 0, 0.55)',
        glow: '0 0 46px rgba(201, 75, 99, 0.28)',
      },
      background: {
        gradient:
          'radial-gradient(circle at 50% -10%, rgba(201,75,99,.28), transparent 36%), radial-gradient(circle at 90% 70%, rgba(201,162,39,.12), transparent 28%), #120a0d',
        overlay: 'linear-gradient(180deg, rgba(18,10,13,0) 0%, rgba(18,10,13,.75) 100%)',
      },
    },
  },
  {
    id: 'forest-letter',
    name: '森系信笺',
    description: '苔藓绿、晨雾与一封没寄出的信。',
    mode: 'light',
    tokens: {
      ...base,
      color: {
        brand: '#5f7f5a',
        brandSoft: '#a7bda2',
        bg: '#f2f5ec',
        bgElevated: '#fbfdf6',
        bgOverlay: '#e3ead9',
        text: '#26332a',
        textMuted: '#67756a',
        textInverse: '#fbfdf6',
        border: '#cfdbc6',
        accent: '#a37b4d',
        success: '#4f8a67',
        warning: '#b28b45',
        danger: '#b45d5d',
      },
      shadow: {
        card: '0 20px 50px rgba(48, 72, 45, 0.14)',
        glow: '0 0 34px rgba(95, 127, 90, 0.2)',
      },
      background: {
        gradient:
          'radial-gradient(circle at 10% 0%, rgba(95,127,90,.14), transparent 32%), radial-gradient(circle at 85% 15%, rgba(163,123,77,.1), transparent 28%), #f2f5ec',
        overlay: 'linear-gradient(180deg, rgba(242,245,236,0) 0%, rgba(242,245,236,.65) 100%)',
      },
    },
  },
  {
    id: 'cyber-neon',
    name: '赛博霓虹',
    description: '雨夜、全息紫青与一点点故障感。',
    mode: 'dark',
    tokens: {
      ...base,
      color: {
        brand: '#7af0ff',
        brandSoft: '#b8f7ff',
        bg: '#070b16',
        bgElevated: '#0e1626',
        bgOverlay: '#040710',
        text: '#ecfaff',
        textMuted: '#94b3c2',
        textInverse: '#041018',
        border: '#1f3a4a',
        accent: '#c77dff',
        success: '#5ff0b5',
        warning: '#ffd166',
        danger: '#ff6b9d',
      },
      shadow: {
        card: '0 24px 70px rgba(0, 0, 0, 0.5)',
        glow: '0 0 50px rgba(122, 240, 255, 0.3)',
      },
      background: {
        gradient:
          'radial-gradient(circle at 80% 0%, rgba(199,125,255,.2), transparent 34%), radial-gradient(circle at 10% 25%, rgba(122,240,255,.16), transparent 30%), linear-gradient(180deg, #070b16 0%, #091021 60%, #070b16 100%)',
        overlay: 'linear-gradient(180deg, rgba(7,11,22,0) 0%, rgba(7,11,22,.78) 100%)',
      },
    },
  },
  {
    id: 'seaside',
    name: '海盐清风',
    description: '蓝白、盐汽水与晒过太阳的白衬衫。',
    mode: 'light',
    tokens: {
      ...base,
      color: {
        brand: '#2f8fae',
        brandSoft: '#8fc9d9',
        bg: '#eef8fb',
        bgElevated: '#ffffff',
        bgOverlay: '#dceef3',
        text: '#1c3542',
        textMuted: '#5e7885',
        textInverse: '#ffffff',
        border: '#cbe1e8',
        accent: '#e0a45c',
        success: '#3f9e85',
        warning: '#c9933f',
        danger: '#c95f5f',
      },
      shadow: {
        card: '0 20px 50px rgba(40, 92, 110, 0.14)',
        glow: '0 0 34px rgba(47, 143, 174, 0.2)',
      },
      background: {
        gradient:
          'radial-gradient(circle at 15% 0%, rgba(47,143,174,.16), transparent 32%), radial-gradient(circle at 85% 12%, rgba(224,164,92,.12), transparent 28%), #eef8fb',
        overlay: 'linear-gradient(180deg, rgba(238,248,251,0) 0%, rgba(238,248,251,.6) 100%)',
      },
    },
  },
  {
    id: 'winter-warm',
    name: '冬日暖房',
    description: '雪、毛毯与一杯热可可的暖光。',
    mode: 'light',
    tokens: {
      ...base,
      color: {
        brand: '#b06a4f',
        brandSoft: '#d8a58f',
        bg: '#f9f3ea',
        bgElevated: '#fffaf4',
        bgOverlay: '#efe5d8',
        text: '#3d3230',
        textMuted: '#7d6d67',
        textInverse: '#fffaf4',
        border: '#e1d2c2',
        accent: '#8f6b4f',
        success: '#6e8b6a',
        warning: '#c08a4a',
        danger: '#b75f5f',
      },
      shadow: {
        card: '0 20px 50px rgba(90, 64, 45, 0.14)',
        glow: '0 0 34px rgba(176, 106, 79, 0.18)',
      },
      background: {
        gradient:
          'radial-gradient(circle at 78% 0%, rgba(176,106,79,.16), transparent 34%), radial-gradient(circle at 12% 28%, rgba(143,107,79,.1), transparent 28%), #f9f3ea',
        overlay: 'linear-gradient(180deg, rgba(249,243,234,0) 0%, rgba(249,243,234,.6) 100%)',
      },
    },
  },
  {
    id: 'paw-orange',
    name: '奶油橙爪',
    description: '白色毛茸茸狗 jio、粉色肉垫与一杯热橙茶。',
    mode: 'light',
    tokens: {
      ...base,
      color: {
        brand: '#e8864a',
        brandSoft: '#f6c39e',
        bg: '#fff8ef',
        bgElevated: '#fffdf9',
        bgOverlay: '#f7e8d8',
        text: '#4a352a',
        textMuted: '#8a6f5e',
        textInverse: '#fffaf4',
        border: '#eed9c7',
        accent: '#f3a6bb',
        success: '#7ba36f',
        warning: '#d99a3f',
        danger: '#c96b5c',
      },
      shadow: {
        card: '0 20px 50px rgba(120, 78, 45, 0.12)',
        glow: '0 0 30px rgba(232, 134, 74, 0.2)',
      },
      background: {
        gradient:
          'radial-gradient(circle at 12% 0%, rgba(232,134,74,.18), transparent 32%), radial-gradient(circle at 88% 8%, rgba(243,166,187,.2), transparent 30%), radial-gradient(circle at 50% 100%, rgba(255,238,222,.8), transparent 48%), #fff8ef',
        overlay: 'linear-gradient(180deg, rgba(255,248,239,0) 0%, rgba(255,248,239,.55) 100%)',
      },
    },
  },
  {
    id: 'paw-blue',
    name: '云朵蓝爪',
    description: '蓝色软垫、白云与粉色肉垫的清爽版本。',
    mode: 'light',
    tokens: {
      ...base,
      color: {
        brand: '#5b9bd5',
        brandSoft: '#a9cbea',
        bg: '#f6fbff',
        bgElevated: '#ffffff',
        bgOverlay: '#e4f1fb',
        text: '#2b3d4a',
        textMuted: '#6d8494',
        textInverse: '#ffffff',
        border: '#d3e6f3',
        accent: '#f3a9bd',
        success: '#6f9f7d',
        warning: '#d5a047',
        danger: '#c96b6f',
      },
      shadow: {
        card: '0 20px 50px rgba(55, 94, 130, 0.12)',
        glow: '0 0 30px rgba(91, 155, 213, 0.2)',
      },
      background: {
        gradient:
          'radial-gradient(circle at 12% 0%, rgba(91,155,213,.18), transparent 32%), radial-gradient(circle at 88% 8%, rgba(243,169,189,.18), transparent 30%), radial-gradient(circle at 50% 100%, rgba(228,241,251,.9), transparent 48%), #f6fbff',
        overlay: 'linear-gradient(180deg, rgba(246,251,255,0) 0%, rgba(246,251,255,.55) 100%)',
      },
    },
  },
];

const presetMap = new Map(themePresets.map((preset) => [preset.id, preset]));

export function getThemePreset(id: string): ThemePreset {
  const fallback = themePresets[0];

  if (!fallback) {
    throw new Error('At least one theme preset is required.');
  }

  return presetMap.get(id) ?? fallback;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

export function mergeTokens(
  baseTokens: ThemeTokens,
  override?: DeepPartial<ThemeTokens> | Record<string, unknown>,
): ThemeTokens {
  if (!override) {
    return baseTokens;
  }

  const result = { ...baseTokens } as Record<string, unknown>;

  for (const [key, value] of Object.entries(override)) {
    const current = result[key];
    result[key] =
      isRecord(value) && isRecord(current)
        ? mergeTokens(current as unknown as ThemeTokens, value as DeepPartial<ThemeTokens>)
        : value;
  }

  return result as unknown as ThemeTokens;
}

export function resolveTheme(
  presetId: string,
  override?: DeepPartial<ThemeTokens> | Record<string, unknown>,
): { preset: ThemePreset; tokens: ThemeTokens } {
  const preset = getThemePreset(presetId);

  return {
    preset,
    tokens: mergeTokens(preset.tokens, override),
  };
}

export function tokensToCssVars(tokens: ThemeTokens): Record<string, string> {
  return {
    '--ds-color-brand': tokens.color.brand,
    '--ds-color-brand-soft': tokens.color.brandSoft,
    '--ds-color-bg': tokens.color.bg,
    '--ds-color-bg-elevated': tokens.color.bgElevated,
    '--ds-color-bg-overlay': tokens.color.bgOverlay,
    '--ds-color-text': tokens.color.text,
    '--ds-color-text-muted': tokens.color.textMuted,
    '--ds-color-text-inverse': tokens.color.textInverse,
    '--ds-color-border': tokens.color.border,
    '--ds-color-accent': tokens.color.accent,
    '--ds-color-success': tokens.color.success,
    '--ds-color-warning': tokens.color.warning,
    '--ds-color-danger': tokens.color.danger,
    '--ds-font-display': tokens.font.display,
    '--ds-font-body': tokens.font.body,
    '--ds-font-hand': tokens.font.hand,
    '--ds-radius-sm': tokens.radius.sm,
    '--ds-radius-md': tokens.radius.md,
    '--ds-radius-lg': tokens.radius.lg,
    '--ds-radius-xl': tokens.radius.xl,
    '--ds-radius-pill': tokens.radius.pill,
    '--ds-shadow-card': tokens.shadow.card,
    '--ds-shadow-glow': tokens.shadow.glow,
    '--ds-motion-fast': tokens.motion.fast,
    '--ds-motion-base': tokens.motion.base,
    '--ds-motion-slow': tokens.motion.slow,
    '--ds-motion-ease': tokens.motion.ease,
    '--ds-bg-gradient': tokens.background.gradient,
    '--ds-bg-overlay': tokens.background.overlay,
  };
}
