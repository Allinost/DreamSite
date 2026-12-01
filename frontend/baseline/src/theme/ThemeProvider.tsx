import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useLayoutEffect,
  useMemo,
  useState,
} from 'react';
import { resolveTheme, themePresets, tokensToCssVars } from './presets';
import type { DeepPartial, ThemeMode, ThemePreset, ThemeTokens } from './types';

interface ThemeContextValue {
  presetId: string;
  presetName: string;
  mode: 'light' | 'dark';
  modePreference: ThemeMode;
  tokens: ThemeTokens;
  presets: ThemePreset[];
  setPreset: (id: string) => void;
  setMode: (mode: ThemeMode) => void;
}

const ThemeContext = createContext<ThemeContextValue | null>(null);

export interface ThemeProviderProps {
  preset: string;
  mode?: ThemeMode;
  tokens?: DeepPartial<ThemeTokens> | Record<string, unknown>;
  children: ReactNode;
}

export function ThemeProvider({ preset, mode = 'auto', tokens, children }: ThemeProviderProps) {
  const [presetId, setPresetId] = useState(preset);
  const [modePreference, setModePreference] = useState<ThemeMode>(mode);
  const [systemMode, setSystemMode] = useState<'light' | 'dark'>('dark');

  useEffect(() => {
    const media = window.matchMedia('(prefers-color-scheme: dark)');
    const update = () => setSystemMode(media.matches ? 'dark' : 'light');

    update();
    media.addEventListener('change', update);

    return () => media.removeEventListener('change', update);
  }, []);

  const resolvedMode = modePreference === 'auto' ? systemMode : modePreference;
  const { preset: activePreset, tokens: resolvedTokens } = useMemo(
    () => resolveTheme(presetId, tokens),
    [presetId, tokens],
  );

  useLayoutEffect(() => {
    const root = document.documentElement;
    const vars = tokensToCssVars(resolvedTokens);

    for (const [name, value] of Object.entries(vars)) {
      root.style.setProperty(name, value);
    }

    root.dataset.mode = resolvedMode;
    root.dataset.theme = presetId;
    root.style.colorScheme = resolvedMode;
  }, [presetId, resolvedMode, resolvedTokens]);

  const setPreset = useCallback((id: string) => {
    if (themePresets.some((item) => item.id === id)) {
      setPresetId(id);
    }
  }, []);

  const setMode = useCallback((next: ThemeMode) => setModePreference(next), []);

  const value = useMemo<ThemeContextValue>(
    () => ({
      presetId,
      presetName: activePreset.name,
      mode: resolvedMode,
      modePreference,
      tokens: resolvedTokens,
      presets: themePresets,
      setPreset,
      setMode,
    }),
    [activePreset.name, modePreference, presetId, resolvedMode, resolvedTokens, setMode, setPreset],
  );

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function useTheme(): ThemeContextValue {
  const value = useContext(ThemeContext);

  if (!value) {
    throw new Error('useTheme must be used inside <ThemeProvider>');
  }

  return value;
}
