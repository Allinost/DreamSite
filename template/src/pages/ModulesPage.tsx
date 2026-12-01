import {
  Badge,
  cn,
  type ModuleCategory,
  moduleCategoryLabels,
  moduleCategoryOrder,
  PageFrame,
} from '@dreamsite/baseline';
import {
  type CatalogEntry,
  type CatalogStatus,
  catalogCategoryOrder,
  moduleCatalog,
} from '@dreamsite/modules/catalog';
import {
  Bot,
  Gamepad2,
  type LucideIcon,
  NotebookPen,
  Palette,
  Rss,
  Settings,
  Users,
  Wand2,
} from 'lucide-react';
import { useState } from 'react';

const categoryIcons: Record<ModuleCategory, LucideIcon> = {
  companion: Bot,
  content: Rss,
  play: Gamepad2,
  record: NotebookPen,
  create: Wand2,
  decor: Palette,
  social: Users,
  system: Settings,
};

const statusLabels: Record<CatalogStatus, string> = {
  ready: '已接入',
  planned: '规划中',
  concept: '概念',
};

const statusVariants: Record<CatalogStatus, 'brand' | 'outline' | 'muted'> = {
  ready: 'brand',
  planned: 'outline',
  concept: 'muted',
};

function ModuleCard({ entry }: { entry: CatalogEntry }) {
  const Icon = categoryIcons[entry.category];

  return (
    <article className="ds-surface flex h-full flex-col rounded-[var(--ds-radius-lg)] p-4 transition duration-300 hover:-translate-y-0.5 hover:border-[var(--ds-color-brand)]">
      <div className="flex items-start justify-between gap-3">
        <div className="flex min-w-0 items-center gap-2.5">
          <span className="flex size-9 shrink-0 items-center justify-center rounded-[var(--ds-radius-md)] bg-[var(--ds-color-bg)] text-[var(--ds-color-brand)]">
            <Icon className="size-4" />
          </span>
          <div className="min-w-0">
            <h3 className="truncate text-sm font-medium text-[var(--ds-color-text)]">
              {entry.name}
            </h3>
            <p className="truncate font-mono text-[9px] text-[var(--ds-color-text-muted)]">
              {entry.id}
            </p>
          </div>
        </div>
        <Badge variant={statusVariants[entry.status]}>{statusLabels[entry.status]}</Badge>
      </div>

      <p className="mt-3 line-clamp-3 text-[11px] leading-5 text-[var(--ds-color-text-muted)]">
        {entry.description}
      </p>

      <div className="mt-auto flex items-center justify-between gap-2 pt-4">
        <div className="flex flex-wrap gap-1">
          {(entry.tags ?? []).slice(0, 2).map((tag) => (
            <span
              key={tag}
              className="rounded-[var(--ds-radius-pill)] bg-[var(--ds-color-bg)] px-2 py-0.5 text-[9px] text-[var(--ds-color-text-muted)]"
            >
              {tag}
            </span>
          ))}
        </div>
        <span className="text-[9px] font-medium tracking-wider text-[var(--ds-color-text-muted)]">
          {entry.priority}
        </span>
      </div>
    </article>
  );
}

export function ModulesPage() {
  const [filter, setFilter] = useState<ModuleCategory | 'all'>('all');
  const readyCount = moduleCatalog.filter((entry) => entry.status === 'ready').length;
  const groups = catalogCategoryOrder
    .filter((category) => filter === 'all' || category === filter)
    .map((category) => ({
      category,
      entries: moduleCatalog.filter((entry) => entry.category === category),
    }))
    .filter((group) => group.entries.length > 0);

  return (
    <PageFrame
      eyebrow="MODULE CATALOG"
      title="像搭一间房间一样，选择你们需要的能力。"
      description="模块可以独立开关、调整位置、替换配置，也可以为单个订单开发私有模块。下面是完整的功能地图与当前接入进度。"
    >
      <div className="mb-8 flex flex-col gap-4 rounded-[var(--ds-radius-lg)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg-elevated)]/40 p-4 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex flex-wrap gap-2">
          <Badge variant="brand">{moduleCatalog.length} 个模块</Badge>
          <Badge variant="success">{readyCount} 个已接入演示</Badge>
          <Badge variant="outline">8 个分类</Badge>
        </div>
        <div className="flex flex-wrap gap-1.5">
          <button
            type="button"
            onClick={() => setFilter('all')}
            className={cn(
              'rounded-[var(--ds-radius-pill)] px-3 py-1.5 text-[10px] transition',
              filter === 'all'
                ? 'bg-[var(--ds-color-brand)] text-[var(--ds-color-text-inverse)]'
                : 'border border-[var(--ds-color-border)] text-[var(--ds-color-text-muted)] hover:border-[var(--ds-color-brand)]',
            )}
          >
            全部
          </button>
          {moduleCategoryOrder.map((category) => (
            <button
              key={category}
              type="button"
              onClick={() => setFilter(category)}
              className={cn(
                'rounded-[var(--ds-radius-pill)] px-3 py-1.5 text-[10px] transition',
                filter === category
                  ? 'bg-[var(--ds-color-brand)] text-[var(--ds-color-text-inverse)]'
                  : 'border border-[var(--ds-color-border)] text-[var(--ds-color-text-muted)] hover:border-[var(--ds-color-brand)]',
              )}
            >
              {moduleCategoryLabels[category]}
            </button>
          ))}
        </div>
      </div>

      <div className="space-y-10">
        {groups.map((group) => {
          const Icon = categoryIcons[group.category];

          return (
            <section key={group.category} id={group.category}>
              <div className="mb-4 flex items-center gap-2">
                <span className="flex size-8 items-center justify-center rounded-[var(--ds-radius-md)] bg-[var(--ds-color-bg-elevated)] text-[var(--ds-color-brand)]">
                  <Icon className="size-4" />
                </span>
                <h2 className="ds-display text-lg font-semibold text-[var(--ds-color-text)]">
                  {moduleCategoryLabels[group.category]}
                </h2>
                <span className="text-[10px] text-[var(--ds-color-text-muted)]">
                  {group.entries.length} 项
                </span>
              </div>
              <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {group.entries.map((entry) => (
                  <ModuleCard key={entry.id} entry={entry} />
                ))}
              </div>
            </section>
          );
        })}
      </div>
    </PageFrame>
  );
}
