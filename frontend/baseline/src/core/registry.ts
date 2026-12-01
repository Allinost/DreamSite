import type { SiteConfig } from '../config/schema';
import type { DreamModule, ResolvedModule } from './types';

export type ModuleRegistry = Map<string, DreamModule>;

export function createModuleRegistry(modules: DreamModule[]): ModuleRegistry {
  const registry: ModuleRegistry = new Map();

  for (const module of modules) {
    const { id, apiVersion, name } = module.manifest;

    if (module.manifest.apiVersion !== 1) {
      throw new Error(
        `Module "${name}" (${id}) uses apiVersion ${apiVersion}; this baseline only supports apiVersion 1.`,
      );
    }

    if (registry.has(id)) {
      throw new Error(`Duplicate module id "${id}". Module ids must be globally unique.`);
    }

    registry.set(id, module);
  }

  return registry;
}

export function resolveModules(config: SiteConfig, registry: ModuleRegistry): ResolvedModule[] {
  const resolved: ResolvedModule[] = [];

  for (const entry of config.modules) {
    if (!entry.enabled) {
      continue;
    }

    const module = registry.get(entry.id);

    if (!module) {
      throw new Error(
        `Site "${config.site.slug}" enables module "${entry.id}", but it is not registered.`,
      );
    }

    const slot = entry.slot ?? module.manifest.slots[0];

    if (!slot) {
      throw new Error(`Module "${entry.id}" does not declare any slot.`);
    }

    if (!module.manifest.slots.includes(slot)) {
      throw new Error(
        `Module "${entry.id}" cannot be placed in slot "${slot}". Allowed: ${module.manifest.slots.join(', ')}.`,
      );
    }

    if (!module.manifest.sizes.includes(entry.size)) {
      throw new Error(
        `Module "${entry.id}" does not support size "${entry.size}". Allowed: ${module.manifest.sizes.join(', ')}.`,
      );
    }

    const parsedConfig = module.manifest.configSchema.parse(
      entry.config ?? module.manifest.defaultConfig,
    );

    resolved.push({
      entry,
      module,
      config: parsedConfig,
      slot,
    });
  }

  return resolved.sort((a, b) => {
    if (a.entry.order !== b.entry.order) {
      return a.entry.order - b.entry.order;
    }

    return a.entry.id.localeCompare(b.entry.id);
  });
}
