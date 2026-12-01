import { type ReactNode, useMemo } from 'react';
import { BrowserRouter, Route, Routes } from 'react-router-dom';
import type { SiteConfig } from '../config/schema';
import { HomePage } from '../layout/HomePage';
import { ModuleRoutePage } from '../layout/ModuleRoutePage';
import { NotFoundPage } from '../layout/NotFoundPage';
import { SiteLayout } from '../layout/SiteLayout';
import { ThemeProvider } from '../theme/ThemeProvider';
import { createModuleRegistry, resolveModules } from './registry';
import { SiteProvider } from './SiteProvider';
import type { DreamModule } from './types';

export interface ExtraRoute {
  path: string;
  element: ReactNode;
}

export interface DreamSiteAppProps {
  config: SiteConfig;
  modules: DreamModule[];
  extraRoutes?: ExtraRoute[];
  /** Optional site-specific home page; defaults to the baseline dashboard. */
  home?: ReactNode;
  /** Optional runtime bootstrap rendered inside SiteProvider. */
  bootstrap?: ReactNode;
}

function childPath(path: string): string {
  return path.replace(/^\/+/, '');
}

export function DreamSiteApp({
  config,
  modules,
  extraRoutes = [],
  home,
  bootstrap,
}: DreamSiteAppProps) {
  const registry = useMemo(() => createModuleRegistry(modules), [modules]);
  const resolvedModules = useMemo(() => resolveModules(config, registry), [config, registry]);

  return (
    <ThemeProvider
      preset={config.theme.preset}
      mode={config.theme.mode}
      tokens={config.theme.tokens}
    >
      <SiteProvider config={config} registry={registry} modules={resolvedModules}>
        {bootstrap}
        <BrowserRouter>
          <Routes>
            <Route element={<SiteLayout />}>
              <Route index element={home ?? <HomePage />} />
              {resolvedModules.flatMap((resolved) => {
                const routes = resolved.module.manifest.routes ?? [];

                if (!resolved.module.Page) {
                  return [];
                }

                return routes.map((route) => (
                  <Route
                    key={`${resolved.module.manifest.id}:${route.path}`}
                    path={childPath(route.path)}
                    element={<ModuleRoutePage resolved={resolved} />}
                  />
                ));
              })}
              {extraRoutes.map((route) => (
                <Route key={route.path} path={childPath(route.path)} element={route.element} />
              ))}
              <Route path="*" element={<NotFoundPage />} />
            </Route>
          </Routes>
        </BrowserRouter>
      </SiteProvider>
    </ThemeProvider>
  );
}
