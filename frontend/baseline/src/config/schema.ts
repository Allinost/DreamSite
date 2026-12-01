import { z } from 'zod';

export const SlotIdSchema = z.string().min(1);
export const ModuleSizeSchema = z.enum(['sm', 'md', 'lg', 'full']);
export const ThemeModeSchema = z.enum(['light', 'dark', 'auto']);

export const ModuleEntrySchema = z.object({
  id: z.string().min(1),
  enabled: z.boolean().default(true),
  slot: SlotIdSchema.optional(),
  order: z.number().int().default(0),
  size: ModuleSizeSchema.default('md'),
  config: z.unknown().optional(),
});

export const NavigationItemSchema = z.object({
  label: z.string().min(1),
  href: z.string().min(1),
  order: z.number().int().default(0),
});

export const CharacterSchema = z.object({
  name: z.string().min(1),
  tagline: z.string().default(''),
  status: z.string().default('在线'),
  initials: z.string().default('梦'),
  stats: z
    .array(
      z.object({
        label: z.string(),
        value: z.string(),
      }),
    )
    .default([]),
});

export const UserSchema = z.object({
  name: z.string().default('user'),
  displayName: z.string().min(1),
  initials: z.string().default('你'),
  note: z.string().default(''),
});

export const WelcomeSchema = z.object({
  greeting: z.string().default('你来了。'),
  suggestions: z.array(z.string()).default([]),
});

export const IdentitySchema = z.object({
  user: UserSchema,
  character: CharacterSchema,
  welcome: WelcomeSchema.default({ greeting: '你来了。', suggestions: [] }),
});

export const HeroSchema = z.object({
  eyebrow: z.string().default('A PRIVATE DREAM SPACE'),
  title: z.string().min(1),
  highlight: z.string().optional(),
  subtitle: z.string().default(''),
  primaryCta: z.object({ label: z.string(), href: z.string() }).optional(),
  secondaryCta: z.object({ label: z.string(), href: z.string() }).optional(),
  character: CharacterSchema.optional(),
  stats: z
    .array(
      z.object({
        label: z.string(),
        value: z.string(),
      }),
    )
    .default([]),
});

export const SiteConfigSchema = z.object({
  schemaVersion: z.literal(1).default(1),
  site: z.object({
    slug: z.string().min(1),
    name: z.string().min(1),
    tagline: z.string().default(''),
    domain: z.string().optional(),
    locale: z.string().default('zh-CN'),
    timezone: z.string().default('Asia/Shanghai'),
    visibility: z.enum(['private', 'unlisted', 'public']).default('private'),
    footerNote: z.string().default(''),
    disclaimer: z.string().default(''),
  }),
  theme: z
    .object({
      preset: z.string().default('sakura-night'),
      mode: ThemeModeSchema.default('auto'),
      tokens: z.record(z.string(), z.unknown()).default({}),
    })
    .default({ preset: 'sakura-night', mode: 'auto', tokens: {} }),
  assets: z
    .object({
      manifest: z.string().optional(),
      baseUrl: z.string().optional(),
    })
    .default({}),
  content: z.record(z.string(), z.string()).default({}),
  identity: IdentitySchema.optional(),
  hero: HeroSchema.optional(),
  layout: z
    .object({
      preset: z
        .enum(['dashboard', 'magazine', 'chat-first', 'scrapbook', 'minimal', 'grid'])
        .default('dashboard'),
      regions: z.record(z.string(), z.array(z.string())).default({}),
    })
    .default({ preset: 'dashboard', regions: {} }),
  modules: z.array(ModuleEntrySchema).default([]),
  navigation: z.array(NavigationItemSchema).default([]),
  features: z.record(z.string(), z.boolean()).default({}),
  seo: z
    .object({
      title: z.string().optional(),
      description: z.string().optional(),
      ogImage: z.string().optional(),
    })
    .default({}),
});

export type SiteConfig = z.output<typeof SiteConfigSchema>;
export type SiteConfigInput = z.input<typeof SiteConfigSchema>;
export type ModuleEntry = z.output<typeof ModuleEntrySchema>;
export type NavigationItem = z.output<typeof NavigationItemSchema>;
export type HeroConfig = z.output<typeof HeroSchema>;
export type IdentityConfig = z.output<typeof IdentitySchema>;
export type CharacterConfig = z.output<typeof CharacterSchema>;
export type UserConfig = z.output<typeof UserSchema>;
export type WelcomeConfig = z.output<typeof WelcomeSchema>;

export function defineSite(input: SiteConfigInput): SiteConfig {
  return SiteConfigSchema.parse(input);
}

export function validateSiteConfig(input: unknown): SiteConfig {
  return SiteConfigSchema.parse(input);
}
