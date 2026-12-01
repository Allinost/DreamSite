import { cn } from './cn';

export type AvatarSize = 'sm' | 'md' | 'lg' | 'xl';

const sizes: Record<AvatarSize, string> = {
  sm: 'size-8 text-xs',
  md: 'size-10 text-sm',
  lg: 'size-14 text-lg',
  xl: 'size-24 text-3xl',
};

export interface AvatarProps {
  initials: string;
  src?: string;
  alt?: string;
  size?: AvatarSize;
  className?: string;
  ring?: boolean;
}

export function Avatar({ initials, src, alt, size = 'md', className, ring = false }: AvatarProps) {
  return (
    <span
      className={cn(
        'relative inline-flex shrink-0 items-center justify-center overflow-hidden rounded-full bg-[linear-gradient(145deg,var(--ds-color-brand),var(--ds-color-accent))] font-semibold text-[var(--ds-color-text-inverse)]',
        ring &&
          'ring-2 ring-[var(--ds-color-brand-soft)] ring-offset-2 ring-offset-[var(--ds-color-bg)]',
        sizes[size],
        className,
      )}
    >
      {src ? <img src={src} alt={alt ?? initials} className="size-full object-cover" /> : initials}
    </span>
  );
}
