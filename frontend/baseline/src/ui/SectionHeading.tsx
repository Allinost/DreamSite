import type { ReactNode } from 'react';
import { cn } from './cn';

export interface SectionHeadingProps {
  eyebrow?: string;
  title: string;
  description?: string;
  action?: ReactNode;
  className?: string;
}

export function SectionHeading({
  eyebrow,
  title,
  description,
  action,
  className,
}: SectionHeadingProps) {
  return (
    <div className={cn('flex flex-wrap items-end justify-between gap-4', className)}>
      <div className="max-w-2xl">
        {eyebrow ? (
          <p className="mb-2 text-[11px] font-semibold uppercase tracking-[0.28em] text-[var(--ds-color-brand)]">
            {eyebrow}
          </p>
        ) : null}
        <h2 className="ds-display text-2xl font-semibold tracking-tight text-[var(--ds-color-text)] sm:text-3xl">
          {title}
        </h2>
        {description ? (
          <p className="mt-2 text-sm leading-6 text-[var(--ds-color-text-muted)]">{description}</p>
        ) : null}
      </div>
      {action}
    </div>
  );
}
