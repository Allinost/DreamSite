import type { ComponentType, LazyExoticComponent } from 'react';
import type { ZodType } from 'zod';
import type { ModuleEntry, SiteConfig } from '../config/schema';

export type ModuleCategory =
  | 'companion'
  | 'content'
  | 'play'
  | 'record'
  | 'create'
  | 'decor'
  | 'social'
  | 'system';

export type ModuleSize = 'sm' | 'md' | 'lg' | 'full';

export interface ModuleRoute {
  path: string;
  label?: string;
}

export interface ModuleNavItem {
  label: string;
  order?: number;
  icon?: string;
}

export interface AiToolDefinition {
  name: string;
  description: string;
  sideEffect: boolean;
  requiresConfirmation?: boolean;
}

export interface ModuleDataPolicy {
  collections: string[];
  exportable: boolean;
  deleteOnUninstall: boolean;
}

export interface ModuleManifest {
  id: string;
  name: string;
  version: string;
  apiVersion: 1;
  minBaseline: string;
  category: ModuleCategory;
  description: string;
  icon?: string;
  slots: string[];
  sizes: ModuleSize[];
  routes?: ModuleRoute[];
  nav?: ModuleNavItem;
  capabilities?: string[];
  permissions?: string[];
  configSchema: ZodType;
  defaultConfig: unknown;
  data?: ModuleDataPolicy;
  aiTools?: AiToolDefinition[];
}

export interface ModuleProps {
  config: unknown;
  site: SiteConfig;
  module: DreamModule;
}

export interface TypedModuleProps<C> {
  config: C;
  site: SiteConfig;
  module: DreamModule;
}

export interface ModuleSettingsProps<C = unknown> {
  config: C;
  onChange: (config: C) => void;
}

export type ModuleComponent =
  | ComponentType<ModuleProps>
  | LazyExoticComponent<ComponentType<ModuleProps>>;

export type TypedModuleComponent<C> =
  | ComponentType<TypedModuleProps<C>>
  | LazyExoticComponent<ComponentType<TypedModuleProps<C>>>;

export interface DreamModule {
  manifest: ModuleManifest;
  Component: ModuleComponent;
  Page?: ModuleComponent;
  Settings?: ComponentType<ModuleSettingsProps>;
}

export interface ResolvedModule {
  entry: ModuleEntry;
  module: DreamModule;
  config: unknown;
  slot: string;
}
