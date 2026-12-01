import { createContext, type ReactNode, useCallback, useContext, useMemo, useState } from 'react';
import type { IdentityConfig, SiteConfig } from '../config/schema';
import type { ModuleRegistry } from './registry';
import type { DreamModule, ResolvedModule } from './types';

interface SiteContextValue {
  config: SiteConfig;
  identity?: IdentityConfig;
  setIdentity: (identity: IdentityConfig | undefined) => void;
  registry: ModuleRegistry;
  modules: ResolvedModule[];
}

const SiteContext = createContext<SiteContextValue | null>(null);

export interface SiteProviderProps {
  config: SiteConfig;
  registry: ModuleRegistry;
  modules: ResolvedModule[];
  children: ReactNode;
}

export function SiteProvider({ config, registry, modules, children }: SiteProviderProps) {
  const [identity, setIdentityState] = useState<IdentityConfig | undefined>(config.identity);
  const setIdentity = useCallback((next: IdentityConfig | undefined) => {
    setIdentityState(next);
  }, []);

  const runtimeConfig = useMemo<SiteConfig>(() => ({ ...config, identity }), [config, identity]);

  const value = useMemo<SiteContextValue>(
    () => ({ config: runtimeConfig, identity, setIdentity, registry, modules }),
    [identity, modules, registry, runtimeConfig, setIdentity],
  );

  return <SiteContext.Provider value={value}>{children}</SiteContext.Provider>;
}

export function useSite(): SiteContextValue {
  const value = useContext(SiteContext);

  if (!value) {
    throw new Error('useSite must be used inside <SiteProvider>');
  }

  return value;
}

export function useModule(id: string): DreamModule | undefined {
  const { registry } = useSite();

  return registry.get(id);
}
