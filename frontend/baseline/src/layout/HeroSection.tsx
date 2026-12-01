import { ArrowRight, Heart, Radio, Sparkles, Star } from 'lucide-react';
import { useSite } from '../core/SiteProvider';
import { Badge } from '../ui/Badge';
import { LinkButton } from '../ui/LinkButton';

export function HeroSection() {
  const { config } = useSite();
  const hero = config.hero;

  if (!hero) {
    return null;
  }

  const character = config.identity?.character ?? hero.character;

  return (
    <section className="relative overflow-hidden px-4 pb-12 pt-14 sm:px-6 sm:pb-16 sm:pt-20 lg:px-8">
      <div className="pointer-events-none absolute left-[8%] top-10 size-40 rounded-full bg-[var(--ds-color-brand)] opacity-10 blur-3xl" />
      <div className="pointer-events-none absolute bottom-0 right-[12%] size-52 rounded-full bg-[var(--ds-color-accent)] opacity-10 blur-3xl" />

      <div className="mx-auto grid max-w-7xl items-center gap-12 lg:grid-cols-[minmax(0,1.1fr)_minmax(340px,0.78fr)]">
        <div className="relative z-10">
          <div className="flex items-center gap-3">
            <span className="h-px w-10 bg-[var(--ds-color-brand)]" />
            <p className="text-[11px] font-semibold uppercase tracking-[0.3em] text-[var(--ds-color-brand)]">
              {hero.eyebrow}
            </p>
          </div>

          <h1 className="ds-display mt-6 max-w-3xl text-[1.75rem] font-semibold leading-[1.18] tracking-tight text-[var(--ds-color-text)] sm:text-5xl lg:text-6xl">
            {hero.title}
            {hero.highlight ? (
              <>
                <br />
                <span className="ds-gradient-text">{hero.highlight}</span>
              </>
            ) : null}
          </h1>

          <p className="mt-6 max-w-xl text-sm leading-7 text-[var(--ds-color-text-muted)] sm:text-base sm:leading-8">
            {hero.subtitle}
          </p>

          <div className="mt-8 flex flex-wrap items-center gap-3">
            {hero.primaryCta ? (
              <LinkButton href={hero.primaryCta.href} size="lg">
                {hero.primaryCta.label}
                <ArrowRight className="size-4" />
              </LinkButton>
            ) : null}
            {hero.secondaryCta ? (
              <LinkButton href={hero.secondaryCta.href} variant="outline" size="lg">
                {hero.secondaryCta.label}
              </LinkButton>
            ) : null}
          </div>

          {hero.stats.length > 0 ? (
            <dl className="mt-10 flex flex-wrap gap-x-10 gap-y-4">
              {hero.stats.map((stat) => (
                <div key={stat.label}>
                  <dt className="text-[10px] uppercase tracking-[0.2em] text-[var(--ds-color-text-muted)]">
                    {stat.label}
                  </dt>
                  <dd className="ds-display mt-1 text-xl font-semibold text-[var(--ds-color-text)]">
                    {stat.value}
                  </dd>
                </div>
              ))}
            </dl>
          ) : null}
        </div>

        {character ? (
          <div className="relative mx-auto w-full max-w-md">
            <div className="absolute -inset-6 rounded-[var(--ds-radius-xl)] bg-[var(--ds-color-brand)] opacity-10 blur-3xl" />
            <div className="ds-surface relative overflow-hidden rounded-[var(--ds-radius-xl)] p-6 shadow-[var(--ds-shadow-card)]">
              <div className="flex items-center justify-between gap-3">
                <Badge variant="brand">
                  <Sparkles className="size-3" />
                  梦角档案
                </Badge>
                <span className="text-[10px] uppercase tracking-[0.24em] text-[var(--ds-color-text-muted)]">
                  01 / 01
                </span>
              </div>

              <div className="relative mx-auto mt-8 flex size-52 items-center justify-center">
                <div className="ds-orbit absolute inset-0 rounded-full border border-dashed border-[var(--ds-color-brand)] opacity-35" />
                <div className="absolute inset-8 rounded-full border border-[var(--ds-color-border)]" />
                <div className="relative flex size-36 items-center justify-center rounded-full bg-[radial-gradient(circle_at_35%_25%,var(--ds-color-brand-soft),var(--ds-color-brand)_48%,var(--ds-color-bg-overlay))] shadow-[var(--ds-shadow-glow)]">
                  <span className="ds-display text-5xl font-semibold text-[var(--ds-color-text-inverse)]">
                    {character.initials}
                  </span>
                </div>
                <span className="ds-float absolute right-1 top-9 flex size-9 items-center justify-center rounded-full border border-[var(--ds-color-border)] bg-[var(--ds-color-bg-elevated)] text-[var(--ds-color-accent)]">
                  <Star className="size-4" />
                </span>
                <span className="ds-float-delayed absolute bottom-7 left-0 flex size-9 items-center justify-center rounded-full border border-[var(--ds-color-border)] bg-[var(--ds-color-bg-elevated)] text-[var(--ds-color-brand)]">
                  <Heart className="size-4" />
                </span>
              </div>

              <div className="relative mt-7 text-center">
                <h2 className="ds-display text-2xl font-semibold text-[var(--ds-color-text)]">
                  {character.name}
                </h2>
                <p className="mt-1 text-xs leading-6 text-[var(--ds-color-text-muted)]">
                  {character.tagline}
                </p>
                <div className="mt-3 inline-flex items-center gap-2 rounded-[var(--ds-radius-pill)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg)] px-3 py-1.5 text-[10px] text-[var(--ds-color-text-muted)]">
                  <span className="size-1.5 animate-pulse rounded-full bg-[var(--ds-color-success)]" />
                  {character.status}
                  <span className="text-[var(--ds-color-border)]">·</span>
                  <Radio className="size-3 text-[var(--ds-color-brand)]" />
                  记忆同步中
                </div>
              </div>

              {character.stats.length > 0 ? (
                <div className="relative mt-6 grid grid-cols-3 divide-x divide-[var(--ds-color-border)] border-t border-[var(--ds-color-border)] pt-5 text-center">
                  {character.stats.map((stat) => (
                    <div key={stat.label} className="px-2">
                      <p className="text-[9px] uppercase tracking-[0.18em] text-[var(--ds-color-text-muted)]">
                        {stat.label}
                      </p>
                      <p className="ds-display mt-1 text-sm font-semibold text-[var(--ds-color-brand)]">
                        {stat.value}
                      </p>
                    </div>
                  ))}
                </div>
              ) : null}
            </div>
          </div>
        ) : null}
      </div>
    </section>
  );
}
