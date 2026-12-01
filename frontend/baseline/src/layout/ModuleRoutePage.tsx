import { Suspense } from 'react';
import { moduleCategoryLabels } from '../core/categories';
import { useSite } from '../core/SiteProvider';
import type { ResolvedModule } from '../core/types';
import { ModuleErrorBoundary } from './ModuleErrorBoundary';
import { PageFrame } from './PageFrame';

export function ModuleRoutePage({ resolved }: { resolved: ResolvedModule }) {
  const { config } = useSite();
  const { module, config: moduleConfig } = resolved;
  const Page = module.Page;

  if (!Page) {
    return null;
  }

  return (
    <PageFrame
      eyebrow={moduleCategoryLabels[module.manifest.category]}
      title={module.manifest.name}
      description={module.manifest.description}
    >
      <ModuleErrorBoundary moduleName={module.manifest.name}>
        <Suspense
          fallback={<div className="ds-surface h-64 animate-pulse rounded-[var(--ds-radius-lg)]" />}
        >
          <Page config={moduleConfig} site={config} module={module} />
        </Suspense>
      </ModuleErrorBoundary>
    </PageFrame>
  );
}
