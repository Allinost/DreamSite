export type ThemeMode = 'light' | 'dark' | 'auto';

export interface ThemeTokens {
  color: {
    brand: string;
    brandSoft: string;
    bg: string;
    bgElevated: string;
    bgOverlay: string;
    text: string;
    textMuted: string;
    textInverse: string;
    border: string;
    accent: string;
    success: string;
    warning: string;
    danger: string;
  };
  font: {
    display: string;
    body: string;
    hand: string;
  };
  radius: {
    sm: string;
    md: string;
    lg: string;
    xl: string;
    pill: string;
  };
  shadow: {
    card: string;
    glow: string;
  };
  motion: {
    fast: string;
    base: string;
    slow: string;
    ease: string;
  };
  background: {
    gradient: string;
    overlay: string;
  };
}

export interface ThemePreset {
  id: string;
  name: string;
  description: string;
  mode: 'light' | 'dark';
  tokens: ThemeTokens;
}

export type DeepPartial<T> = {
  [K in keyof T]?: T[K] extends object ? DeepPartial<T[K]> : T[K];
};
