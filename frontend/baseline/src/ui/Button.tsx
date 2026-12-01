import type { ButtonHTMLAttributes } from 'react';
import { cn } from './cn';

export type ButtonVariant = 'primary' | 'secondary' | 'ghost' | 'outline' | 'soft';
export type ButtonSize = 'sm' | 'md' | 'lg' | 'icon';

const variantClasses: Record<ButtonVariant, string> = {
  primary:
    'bg-[var(--ds-color-brand)] text-[var(--ds-color-text-inverse)] shadow-[var(--ds-shadow-glow)] hover:brightness-110 active:brightness-95',
  secondary:
    'ds-surface text-[var(--ds-color-text)] hover:border-[var(--ds-color-brand)] hover:text-[var(--ds-color-brand)]',
  ghost:
    'text-[var(--ds-color-text-muted)] hover:bg-[var(--ds-color-bg-elevated)] hover:text-[var(--ds-color-text)]',
  outline:
    'border border-[var(--ds-color-border)] bg-transparent text-[var(--ds-color-text)] hover:border-[var(--ds-color-brand)] hover:text-[var(--ds-color-brand)]',
  soft: 'bg-[var(--ds-color-bg-elevated)] text-[var(--ds-color-brand)] hover:brightness-110',
};

const sizeClasses: Record<ButtonSize, string> = {
  sm: 'h-8 px-3 text-xs',
  md: 'h-10 px-4 text-sm',
  lg: 'h-12 px-6 text-base',
  icon: 'size-10 p-0',
};

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
  size?: ButtonSize;
}

export function buttonClassName({
  variant = 'primary',
  size = 'md',
  className,
}: Pick<ButtonProps, 'variant' | 'size' | 'className'> = {}): string {
  return cn(
    'inline-flex shrink-0 items-center justify-center gap-2 rounded-[var(--ds-radius-pill)] font-medium tracking-wide transition-all duration-200 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--ds-color-brand)] focus-visible:ring-offset-2 focus-visible:ring-offset-[var(--ds-color-bg)] disabled:pointer-events-none disabled:opacity-45',
    variantClasses[variant],
    sizeClasses[size],
    className,
  );
}

export function Button({
  className,
  variant = 'primary',
  size = 'md',
  type = 'button',
  ...props
}: ButtonProps) {
  return (
    <button type={type} className={buttonClassName({ variant, size, className })} {...props} />
  );
}
