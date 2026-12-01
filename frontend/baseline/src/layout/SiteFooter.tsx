import { Heart } from 'lucide-react';
import { useSite } from '../core/SiteProvider';
import { SmartLink } from './SmartLink';

export function SiteFooter() {
  const { config } = useSite();
  const links =
    config.navigation.length > 0 ? config.navigation : [{ label: '首页', href: '/', order: 0 }];

  return (
    <footer className="relative z-10 mt-20 border-t border-[var(--ds-color-border)] px-4 py-10 sm:px-6 lg:px-8">
      <div className="mx-auto flex max-w-7xl flex-col gap-6 sm:flex-row sm:items-start sm:justify-between">
        <div className="max-w-md">
          <p className="ds-display text-lg font-semibold text-[var(--ds-color-text)]">
            {config.site.name}
          </p>
          <p className="mt-2 text-xs leading-6 text-[var(--ds-color-text-muted)]">
            {config.site.footerNote || config.site.tagline}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-4 text-[11px] text-[var(--ds-color-text-muted)]">
          {links.map((item) => (
            <SmartLink
              key={item.href}
              href={item.href}
              className="transition-colors hover:text-[var(--ds-color-brand)]"
            >
              {item.label}
            </SmartLink>
          ))}
        </div>
      </div>
      <div className="mx-auto mt-8 flex max-w-7xl flex-col gap-2 border-t border-[var(--ds-color-border)] pt-5 text-[10px] leading-5 text-[var(--ds-color-text-muted)] sm:flex-row sm:items-center sm:justify-between">
        <p className="inline-flex items-center gap-1.5">
          <Heart className="size-3 text-[var(--ds-color-brand)]" />
          为每一段想象，留一个只属于你的地方。
        </p>
        <p>{config.site.disclaimer || '演示站内容均为虚构，非官方同人作品。'}</p>
      </div>
    </footer>
  );
}
