import type { HTMLAttributes } from 'react';
import { cn } from './cn';

export type BadgeVariant = 'brand' | 'muted' | 'accent' | 'success' | 'outline';

const variants: Record<BadgeVariant, string> = {
  brand:
    'bg-[var(--ds-color-brand)] text-[var(--ds-color-text-inverse)] shadow-[var(--ds-shadow-glow)]',
  muted: 'bg-[var(--ds-color-bg-elevated)] text-[var(--ds-color-text-muted)]',
  accent: 'bg-[var(--ds-color-accent)] text-[var(--ds-color-text-inverse)]',
  success: 'bg-[var(--ds-color-success)] text-[var(--ds-color-text-inverse)]',
  outline: 'border border-[var(--ds-color-border)] text-[var(--ds-color-text-muted)]',
};

export interface BadgeProps extends HTMLAttributes<HTMLSpanElement> {
  variant?: BadgeVariant;
}

export function Badge({ className, variant = 'muted', ...props }: BadgeProps) {
  return (
    <span
      className={cn(
        'inline-flex items-center gap-1 rounded-[var(--ds-radius-pill)] px-2.5 py-1 text-[11px] font-medium tracking-wide',
        variants[variant],
        className,
      )}
      {...props}
    />
  );
}
