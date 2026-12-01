import type { ReactNode } from 'react';
import { useSite } from '../core/SiteProvider';
import { cn } from '../ui/cn';
import { ModuleHost } from './ModuleHost';

export interface RegionProps {
  slot: string;
  className?: string;
  empty?: ReactNode;
}

export function Region({ slot, className, empty = null }: RegionProps) {
  const { modules } = useSite();
  const items = modules.filter((module) => module.slot === slot);

  if (items.length === 0) {
    return <>{empty}</>;
  }

  return (
    <div className={cn('flex flex-col gap-5', className)}>
      {items.map((resolved) => (
        <ModuleHost key={resolved.entry.id} resolved={resolved} />
      ))}
    </div>
  );
}
