import { describe, expect, it } from 'vitest';
import { z } from 'zod';
import { defineSite } from '../config/schema';
import { defineModule } from './define-module';
import { createModuleRegistry, resolveModules } from './registry';

function TestComponent() {
  return null;
}

function makeModule(id: string, overrides: Record<string, unknown> = {}) {
  const configSchema = z.object({
    tone: z.enum(['quiet', 'playful']).default('quiet'),
  });

  return defineModule({
    manifest: {
      id,
      name: id,
      version: '1.0.0',
      apiVersion: 1,
      minBaseline: '>=0.1.0',
      category: 'companion',
      description: 'test module',
      slots: ['main', 'aside'],
      sizes: ['md'],
      configSchema,
      defaultConfig: configSchema.parse({}),
      ...overrides,
    },
    Component: TestComponent,
  });
}

describe('createModuleRegistry', () => {
  it('registers modules by id', () => {
    const registry = createModuleRegistry([makeModule('chat'), makeModule('feed')]);

    expect(registry.size).toBe(2);
    expect(registry.get('chat')?.manifest.id).toBe('chat');
  });

  it('rejects duplicate ids', () => {
    expect(() => createModuleRegistry([makeModule('chat'), makeModule('chat')])).toThrow(
      /Duplicate module id/,
    );
  });

  it('rejects unsupported api versions', () => {
    expect(() => createModuleRegistry([makeModule('chat', { apiVersion: 2 })])).toThrow(
      /apiVersion/,
    );
  });
});

describe('resolveModules', () => {
  it('filters disabled modules and validates config', () => {
    const registry = createModuleRegistry([makeModule('chat'), makeModule('feed')]);
    const site = defineSite({
      site: { slug: 'test', name: 'Test' },
      modules: [
        { id: 'chat', order: 20, config: { tone: 'playful' } },
        { id: 'feed', enabled: false, slot: 'aside' },
      ],
    });

    const resolved = resolveModules(site, registry);

    expect(resolved).toHaveLength(1);
    expect(resolved[0]?.entry.id).toBe('chat');
    expect(resolved[0]?.slot).toBe('main');
    expect(resolved[0]?.config).toEqual({ tone: 'playful' });
  });

  it('uses the manifest default slot and config', () => {
    const registry = createModuleRegistry([makeModule('chat')]);
    const site = defineSite({
      site: { slug: 'test', name: 'Test' },
      modules: [{ id: 'chat' }],
    });

    const resolved = resolveModules(site, registry);

    expect(resolved[0]?.slot).toBe('main');
    expect(resolved[0]?.config).toEqual({ tone: 'quiet' });
  });

  it('rejects unknown modules', () => {
    const registry = createModuleRegistry([makeModule('chat')]);
    const site = defineSite({
      site: { slug: 'test', name: 'Test' },
      modules: [{ id: 'missing' }],
    });

    expect(() => resolveModules(site, registry)).toThrow(/not registered/);
  });

  it('rejects slots the module does not allow', () => {
    const registry = createModuleRegistry([makeModule('chat')]);
    const site = defineSite({
      site: { slug: 'test', name: 'Test' },
      modules: [{ id: 'chat', slot: 'footer' }],
    });

    expect(() => resolveModules(site, registry)).toThrow(/cannot be placed/);
  });

  it('rejects sizes the module does not support', () => {
    const registry = createModuleRegistry([makeModule('chat')]);
    const site = defineSite({
      site: { slug: 'test', name: 'Test' },
      modules: [{ id: 'chat', size: 'full' }],
    });

    expect(() => resolveModules(site, registry)).toThrow(/does not support size/);
  });
});

describe('defineSite', () => {
  it('applies defaults', () => {
    const site = defineSite({ site: { slug: 'hikari', name: '光之间' } });

    expect(site.schemaVersion).toBe(1);
    expect(site.theme.preset).toBe('sakura-night');
    expect(site.layout.preset).toBe('dashboard');
    expect(site.modules).toEqual([]);
    expect(site.features).toEqual({});
  });

  it('rejects an empty site slug', () => {
    expect(() => defineSite({ site: { slug: '', name: 'X' } })).toThrow();
  });

  it('keeps order-configured identity', () => {
    const site = defineSite({
      site: { slug: 'rabbit-house', name: '汪汪狗狗屋' },
      identity: {
        user: { displayName: '兔兔' },
        character: { name: '狗狗女王' },
        welcome: { greeting: '兔兔，你来了。', suggestions: ['摸头'] },
      },
    });

    expect(site.identity?.user.displayName).toBe('兔兔');
    expect(site.identity?.character.name).toBe('狗狗女王');
    expect(site.identity?.welcome.greeting).toBe('兔兔，你来了。');
    expect(site.identity?.welcome.suggestions).toEqual(['摸头']);
  });
});
