import { Suspense } from 'react';
import { useSite } from '../core/SiteProvider';
import type { ResolvedModule } from '../core/types';
import { cn } from '../ui/cn';
import { ModuleErrorBoundary } from './ModuleErrorBoundary';

function ModuleSkeleton() {
  return (
    <div className="ds-surface h-44 animate-pulse rounded-[var(--ds-radius-lg)] p-5">
      <div className="h-3 w-24 rounded-full bg-[var(--ds-color-border)]" />
      <div className="mt-4 h-8 w-2/3 rounded-full bg-[var(--ds-color-border)]" />
      <div className="mt-8 h-3 w-full rounded-full bg-[var(--ds-color-border)]" />
      <div className="mt-3 h-3 w-4/5 rounded-full bg-[var(--ds-color-border)]" />
    </div>
  );
}

export interface ModuleHostProps {
  resolved: ResolvedModule;
  className?: string;
}

export function ModuleHost({ resolved, className }: ModuleHostProps) {
  const { config } = useSite();
  const { module, config: moduleConfig, entry } = resolved;
  const Component = module.Component;

  return (
    <ModuleErrorBoundary
      key={`${module.manifest.id}-${module.manifest.version}`}
      moduleName={module.manifest.name}
    >
      <Suspense fallback={<ModuleSkeleton />}>
        <div
          data-module-id={module.manifest.id}
          data-module-size={entry.size}
          className={cn('w-full', className)}
        >
          <Component config={moduleConfig} site={config} module={module} />
        </div>
      </Suspense>
    </ModuleErrorBoundary>
  );
}
