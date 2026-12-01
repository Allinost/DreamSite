import { ArrowLeft } from 'lucide-react';
import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';
import { cn } from '../ui/cn';

export interface PageFrameProps {
  eyebrow?: string;
  title: string;
  description?: string;
  children: ReactNode;
  className?: string;
  backTo?: string;
  backLabel?: string;
}

export function PageFrame({
  eyebrow,
  title,
  description,
  children,
  className,
  backTo = '/',
  backLabel = '返回首页',
}: PageFrameProps) {
  return (
    <div className={cn('mx-auto max-w-7xl px-4 py-12 sm:px-6 sm:py-16 lg:px-8', className)}>
      <Link
        to={backTo}
        className="inline-flex items-center gap-1.5 text-xs text-[var(--ds-color-text-muted)] transition hover:text-[var(--ds-color-brand)]"
      >
        <ArrowLeft className="size-3.5" />
        {backLabel}
      </Link>
      <header className="mt-6 max-w-3xl">
        {eyebrow ? (
          <p className="text-[11px] font-semibold uppercase tracking-[0.28em] text-[var(--ds-color-brand)]">
            {eyebrow}
          </p>
        ) : null}
        <h1 className="ds-display mt-3 text-3xl font-semibold tracking-tight text-[var(--ds-color-text)] sm:text-4xl">
          {title}
        </h1>
        {description ? (
          <p className="mt-4 text-sm leading-7 text-[var(--ds-color-text-muted)]">{description}</p>
        ) : null}
      </header>
      <div className="mt-10">{children}</div>
    </div>
  );
}
