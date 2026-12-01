import { Menu, MoonStar, X } from 'lucide-react';
import { useState } from 'react';
import { Link, NavLink } from 'react-router-dom';
import { useSite } from '../core/SiteProvider';
import { useTheme } from '../theme/ThemeProvider';
import { Badge } from '../ui/Badge';
import { Button } from '../ui/Button';
import { cn } from '../ui/cn';

interface NavItem {
  label: string;
  href: string;
  order: number;
}

function ThemeSwitcher() {
  const { presetId, presets, setPreset } = useTheme();

  return (
    <div className="flex items-center gap-1.5">
      <label className="sr-only" htmlFor="theme-preset">
        主题
      </label>
      <select
        id="theme-preset"
        value={presetId}
        onChange={(event) => setPreset(event.target.value)}
        className="h-9 max-w-[7.5rem] rounded-[var(--ds-radius-pill)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg-elevated)] px-3 text-xs text-[var(--ds-color-text)] outline-none transition focus:border-[var(--ds-color-brand)]"
      >
        {presets.map((preset) => (
          <option key={preset.id} value={preset.id}>
            {preset.name}
          </option>
        ))}
      </select>
    </div>
  );
}

export function SiteHeader() {
  const { config, modules } = useSite();
  const [mobileOpen, setMobileOpen] = useState(false);

  const moduleNav: NavItem[] = modules.flatMap(({ module }) => {
    const nav = module.manifest.nav;
    const href = module.manifest.routes?.[0]?.path;

    if (!nav || !href) {
      return [];
    }

    return [{ label: nav.label, href, order: nav.order ?? 100 }];
  });

  const byHref = new Map<string, NavItem>();

  for (const item of [
    { label: '首页', href: '/', order: -100 },
    ...config.navigation,
    ...moduleNav,
  ]) {
    if (!byHref.has(item.href)) {
      byHref.set(item.href, { ...item, order: item.order ?? 0 });
    }
  }

  const navItems = [...byHref.values()].sort((a, b) => a.order - b.order);

  return (
    <header className="ds-header sticky top-0 z-50 border-b border-[var(--ds-color-border)]">
      <div className="mx-auto flex h-16 max-w-7xl items-center justify-between gap-4 px-4 sm:px-6 lg:px-8">
        <Link to="/" className="group flex min-w-0 items-center gap-2.5">
          <span className="relative flex size-9 shrink-0 items-center justify-center rounded-full border border-[var(--ds-color-brand)]/40 bg-[var(--ds-color-bg-elevated)] text-[var(--ds-color-brand)] shadow-[var(--ds-shadow-glow)]">
            <MoonStar className="size-4" />
            <span className="absolute -right-0.5 -top-0.5 size-1.5 rounded-full bg-[var(--ds-color-accent)]" />
          </span>
          <span className="min-w-0">
            <span className="ds-display block truncate text-sm font-semibold tracking-wide text-[var(--ds-color-text)] group-hover:text-[var(--ds-color-brand)]">
              {config.site.name}
            </span>
            <span className="block truncate text-[10px] tracking-[0.18em] text-[var(--ds-color-text-muted)]">
              {config.site.tagline || 'PRIVATE DREAM SPACE'}
            </span>
          </span>
        </Link>

        <nav className="hidden items-center gap-1 lg:flex" aria-label="主导航">
          {navItems.map((item) => (
            <NavLink
              key={item.href}
              to={item.href}
              end={item.href === '/'}
              className={({ isActive }) =>
                cn(
                  'rounded-[var(--ds-radius-pill)] px-3 py-2 text-xs font-medium transition-colors',
                  isActive
                    ? 'bg-[var(--ds-color-bg-elevated)] text-[var(--ds-color-brand)]'
                    : 'text-[var(--ds-color-text-muted)] hover:text-[var(--ds-color-text)]',
                )
              }
            >
              {item.label}
            </NavLink>
          ))}
        </nav>

        <div className="flex items-center gap-2">
          {config.features.demo ? (
            <Badge variant="outline" className="hidden lg:inline-flex">
              DEMO
            </Badge>
          ) : null}
          <ThemeSwitcher />
          <Button
            variant="ghost"
            size="icon"
            className="size-9 lg:hidden"
            onClick={() => setMobileOpen((open) => !open)}
            aria-label={mobileOpen ? '关闭菜单' : '打开菜单'}
            aria-expanded={mobileOpen}
          >
            {mobileOpen ? <X className="size-4" /> : <Menu className="size-4" />}
          </Button>
        </div>
      </div>

      {mobileOpen ? (
        <nav
          className="border-t border-[var(--ds-color-border)] px-4 py-3 lg:hidden"
          aria-label="移动导航"
        >
          <div className="flex flex-wrap gap-2">
            {navItems.map((item) => (
              <NavLink
                key={item.href}
                to={item.href}
                end={item.href === '/'}
                onClick={() => setMobileOpen(false)}
                className={({ isActive }) =>
                  cn(
                    'rounded-[var(--ds-radius-pill)] px-3 py-2 text-xs',
                    isActive
                      ? 'bg-[var(--ds-color-brand)] text-[var(--ds-color-text-inverse)]'
                      : 'bg-[var(--ds-color-bg-elevated)] text-[var(--ds-color-text-muted)]',
                  )
                }
              >
                {item.label}
              </NavLink>
            ))}
          </div>
        </nav>
      ) : null}
    </header>
  );
}
