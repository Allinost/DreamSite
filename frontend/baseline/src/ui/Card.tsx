import type { HTMLAttributes, ReactNode } from 'react';
import { cn } from './cn';

export function Card({ className, ...props }: HTMLAttributes<HTMLDivElement>) {
  return (
    <div
      className={cn(
        'ds-surface rounded-[var(--ds-radius-lg)] p-5 shadow-[var(--ds-shadow-card)]',
        className,
      )}
      {...props}
    />
  );
}

export function CardHeader({
  title,
  description,
  action,
  className,
}: {
  title: string;
  description?: string;
  action?: ReactNode;
  className?: string;
}) {
  return (
    <div className={cn('flex items-start justify-between gap-4', className)}>
      <div className="min-w-0">
        <h3 className="ds-display text-lg font-semibold text-[var(--ds-color-text)]">{title}</h3>
        {description ? (
          <p className="mt-1 text-xs leading-5 text-[var(--ds-color-text-muted)]">{description}</p>
        ) : null}
      </div>
      {action}
    </div>
  );
}
