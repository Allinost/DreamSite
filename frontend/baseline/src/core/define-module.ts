import type { ComponentType } from 'react';
import type { ZodType } from 'zod';
import type {
  DreamModule,
  ModuleManifest,
  ModuleSettingsProps,
  TypedModuleComponent,
} from './types';

export interface DefineModuleInput<C> {
  manifest: Omit<ModuleManifest, 'configSchema' | 'defaultConfig'> & {
    configSchema: ZodType<C>;
    defaultConfig: C;
  };
  Component: TypedModuleComponent<C>;
  Page?: TypedModuleComponent<C>;
  Settings?: ComponentType<ModuleSettingsProps<C>>;
}

/**
 * Registers a module with end-to-end config typing. The runtime stores config as
 * unknown because modules are heterogeneous; the manifest schema remains the
 * source of truth for validation.
 */
export function defineModule<C>(input: DefineModuleInput<C>): DreamModule {
  return input as unknown as DreamModule;
}
