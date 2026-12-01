import {
  Badge,
  Button,
  cn,
  HeroSection,
  LinkButton,
  ModuleHost,
  type ModuleSize,
  SectionHeading,
  useSite,
} from '@dreamsite/baseline';
import {
  ChevronDown,
  ChevronUp,
  Eye,
  EyeOff,
  LayoutGrid,
  RotateCcw,
  Save,
  Settings2,
  Sparkles,
} from 'lucide-react';
import { useEffect, useMemo, useState } from 'react';

const STORAGE_KEY = 'dreamsite.template.homeLayout.v2';
const sizes: Array<{ value: ModuleSize; label: string }> = [
  { value: 'sm', label: '小' },
  { value: 'md', label: '中' },
  { value: 'lg', label: '大' },
  { value: 'full', label: '全宽' },
];

const spanClasses: Record<ModuleSize, string> = {
  sm: 'md:col-span-6 lg:col-span-4',
  md: 'md:col-span-6 lg:col-span-6',
  lg: 'md:col-span-6 lg:col-span-8',
  full: 'md:col-span-6 lg:col-span-12',
};

interface Tile {
  id: string;
  size: ModuleSize;
  order: number;
  visible: boolean;
}

function defaultTiles(modules: ReturnType<typeof useSite>['modules']): Tile[] {
  return modules.map((module, index) => ({
    id: module.entry.id,
    size: module.entry.size,
    order: module.entry.order || index * 10,
    visible: true,
  }));
}

function mergeTiles(stored: Tile[], modules: ReturnType<typeof useSite>['modules']): Tile[] {
  const byId = new Map(stored.map((tile) => [tile.id, tile]));

  return modules.map((module, index) => {
    const saved = byId.get(module.entry.id);

    return {
      id: module.entry.id,
      size: saved?.size ?? module.entry.size,
      order: saved?.order ?? module.entry.order ?? index * 10,
      visible: saved?.visible ?? true,
    };
  });
}

function loadTiles(modules: ReturnType<typeof useSite>['modules']): Tile[] {
  if (typeof window === 'undefined') {
    return defaultTiles(modules);
  }

  try {
    const raw = localStorage.getItem(STORAGE_KEY);

    if (!raw) {
      return defaultTiles(modules);
    }

    const parsed = JSON.parse(raw) as Tile[];

    if (!Array.isArray(parsed)) {
      return defaultTiles(modules);
    }

    return mergeTiles(parsed, modules);
  } catch {
    return defaultTiles(modules);
  }
}

function TileControls({
  tile,
  title,
  onChange,
  onMove,
  onToggle,
}: {
  tile: Tile;
  title: string;
  onChange: (size: ModuleSize) => void;
  onMove: (delta: number) => void;
  onToggle: () => void;
}) {
  return (
    <div className="mb-2 rounded-[var(--ds-radius-md)] border border-dashed border-[var(--ds-color-brand)]/50 bg-[var(--ds-color-bg-elevated)]/80 p-2.5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="truncate text-[11px] font-medium text-[var(--ds-color-text)]">{title}</p>
        <div className="flex items-center gap-1">
          <button
            type="button"
            onClick={() => onMove(-1)}
            className="flex size-7 items-center justify-center rounded-full border border-[var(--ds-color-border)] text-[var(--ds-color-text-muted)] hover:border-[var(--ds-color-brand)]"
            aria-label="上移"
          >
            <ChevronUp className="size-3.5" />
          </button>
          <button
            type="button"
            onClick={() => onMove(1)}
            className="flex size-7 items-center justify-center rounded-full border border-[var(--ds-color-border)] text-[var(--ds-color-text-muted)] hover:border-[var(--ds-color-brand)]"
            aria-label="下移"
          >
            <ChevronDown className="size-3.5" />
          </button>
          <button
            type="button"
            onClick={onToggle}
            className="flex size-7 items-center justify-center rounded-full border border-[var(--ds-color-border)] text-[var(--ds-color-text-muted)] hover:border-[var(--ds-color-brand)]"
            aria-label="隐藏模块"
          >
            <EyeOff className="size-3.5" />
          </button>
        </div>
      </div>
      <div className="mt-2 flex flex-wrap items-center gap-1.5">
        <span className="text-[9px] uppercase tracking-[0.16em] text-[var(--ds-color-text-muted)]">
          显示大小
        </span>
        {sizes.map((size) => (
          <button
            key={size.value}
            type="button"
            onClick={() => onChange(size.value)}
            className={
              tile.size === size.value
                ? 'rounded-[var(--ds-radius-pill)] bg-[var(--ds-color-brand)] px-2.5 py-1 text-[10px] text-[var(--ds-color-text-inverse)]'
                : 'rounded-[var(--ds-radius-pill)] border border-[var(--ds-color-border)] px-2.5 py-1 text-[10px] text-[var(--ds-color-text-muted)] transition hover:border-[var(--ds-color-brand)]'
            }
          >
            {size.label}
          </button>
        ))}
      </div>
    </div>
  );
}

export function TemplateHomePage() {
  const { modules } = useSite();
  const [tiles, setTiles] = useState<Tile[]>(() => loadTiles(modules));
  const [editing, setEditing] = useState(false);
  const [saving, setSaving] = useState(false);
  const [persistStatus, setPersistStatus] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;

    fetch('/api/v1/site/layout')
      .then(async (response) => {
        if (!response.ok) {
          return null;
        }

        return (await response.json()) as {
          configured?: boolean;
          layout?: { tiles?: Tile[] };
        };
      })
      .then((data) => {
        if (cancelled || !data?.configured || !Array.isArray(data.layout?.tiles)) {
          return;
        }

        setTiles(mergeTiles(data.layout.tiles, modules));
      })
      .catch(() => {
        // Static demo mode: keep the local layout.
      });

    return () => {
      cancelled = true;
    };
  }, [modules]);

  const orderedTiles = useMemo(
    () => [...tiles].sort((a, b) => a.order - b.order || a.id.localeCompare(b.id)),
    [tiles],
  );

  const active = orderedTiles
    .filter((tile) => tile.visible)
    .flatMap((tile) => {
      const resolved = modules.find((module) => module.entry.id === tile.id);
      return resolved ? [{ tile, resolved }] : [];
    });

  const hidden = orderedTiles.filter((tile) => !tile.visible);

  function save(next: Tile[]) {
    setTiles(next);

    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(next));
    } catch {
      // Layout still works for this session when storage is unavailable.
    }
  }

  function updateTile(id: string, patch: Partial<Tile>) {
    save(tiles.map((tile) => (tile.id === id ? { ...tile, ...patch } : tile)));
  }

  function moveTile(id: string, delta: number) {
    const sorted = [...tiles].sort((a, b) => a.order - b.order || a.id.localeCompare(b.id));
    const index = sorted.findIndex((tile) => tile.id === id);
    const target = sorted[index + delta];

    if (index < 0 || !target) {
      return;
    }

    const currentOrder = sorted[index]?.order ?? 0;
    const targetOrder = target.order;

    save(
      tiles.map((tile) => {
        if (tile.id === id) {
          return { ...tile, order: targetOrder };
        }

        if (tile.id === target.id) {
          return { ...tile, order: currentOrder };
        }

        return tile;
      }),
    );
  }

  function resetLayout() {
    save(defaultTiles(modules));
    setPersistStatus(null);
  }

  async function saveToOrder() {
    const token = sessionStorage.getItem('dreamsite.adminToken');

    if (!token) {
      setPersistStatus('没有找到管理令牌；布局已保存在当前浏览器，登录 /manage 后再保存到订单。');
      return;
    }

    setSaving(true);
    setPersistStatus(null);

    try {
      const response = await fetch('/api/v1/admin/layout', {
        method: 'PUT',
        headers: {
          'content-type': 'application/json',
          'X-Admin-Token': token,
        },
        body: JSON.stringify({ tiles }),
      });

      if (!response.ok) {
        throw new Error(`HTTP ${response.status}`);
      }

      setPersistStatus('已保存到订单布局，其他设备访问同一站点也会看到。');
    } catch {
      setPersistStatus('保存到订单失败；本地布局仍然保留，可以稍后重试。');
    } finally {
      setSaving(false);
    }
  }

  return (
    <>
      <HeroSection />

      <section id="home-grid" className="px-4 pb-12 pt-4 sm:px-6 lg:px-8">
        <div className="mx-auto max-w-7xl">
          <SectionHeading
            eyebrow="YOUR PAW-LAID PLAN"
            title="狗狗女王的狗堡"
            description="兔兔，这里的一切都可以按你的习惯摆放。桌面 12 栏、平板 6 栏、手机 1 栏；编辑模式可以调整模块顺序、显示大小和是否出现。"
            action={
              <div className="flex flex-wrap items-center gap-2">
                <Badge variant="outline" className="hidden sm:inline-flex">
                  <LayoutGrid className="size-3" />
                  网格布局
                </Badge>
                <LinkButton href="/manage" variant="ghost" size="sm">
                  <Settings2 className="size-3.5" />
                  管理 AI
                </LinkButton>
                <Button
                  variant={editing ? 'primary' : 'outline'}
                  size="sm"
                  onClick={() => setEditing((current) => !current)}
                >
                  <LayoutGrid className="size-3.5" />
                  {editing ? '完成编辑' : '编辑首页'}
                </Button>
              </div>
            }
          />

          {editing ? (
            <div className="mt-5 flex flex-wrap items-center justify-between gap-3 rounded-[var(--ds-radius-lg)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg-elevated)]/45 px-4 py-3">
              <p className="inline-flex items-center gap-1.5 text-[11px] text-[var(--ds-color-text-muted)]">
                <Sparkles className="size-3.5 text-[var(--ds-color-brand)]" />
                用「上移 /
                下移」调整顺序，用「显示大小」改变网格占比；有管理令牌时可保存到订单，否则保存在当前浏览器。
              </p>
              <div className="flex flex-wrap items-center gap-2">
                {persistStatus ? (
                  <span className="text-[10px] text-[var(--ds-color-text-muted)]">
                    {persistStatus}
                  </span>
                ) : null}
                <Button variant="outline" size="sm" onClick={saveToOrder} disabled={saving}>
                  <Save className="size-3.5" />
                  {saving ? '保存中…' : '保存到订单'}
                </Button>
                <Button variant="ghost" size="sm" onClick={resetLayout}>
                  <RotateCcw className="size-3.5" />
                  重置布局
                </Button>
              </div>
            </div>
          ) : null}

          <div className="mt-6 grid grid-cols-1 gap-5 md:grid-cols-6 lg:grid-cols-12">
            {active.map(({ tile, resolved }) => (
              <div
                key={tile.id}
                className={cn(
                  'min-w-0',
                  spanClasses[tile.size],
                  editing &&
                    'rounded-[var(--ds-radius-lg)] border border-dashed border-[var(--ds-color-brand)]/35 p-2',
                )}
              >
                {editing ? (
                  <TileControls
                    tile={tile}
                    title={resolved.module.manifest.name}
                    onChange={(size) => updateTile(tile.id, { size })}
                    onMove={(delta) => moveTile(tile.id, delta)}
                    onToggle={() => updateTile(tile.id, { visible: false })}
                  />
                ) : null}
                <ModuleHost resolved={resolved} />
              </div>
            ))}
          </div>

          {editing && hidden.length > 0 ? (
            <div className="mt-6 rounded-[var(--ds-radius-lg)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg-elevated)]/45 p-4">
              <p className="text-[10px] uppercase tracking-[0.2em] text-[var(--ds-color-text-muted)]">
                已隐藏的模块
              </p>
              <div className="mt-2 flex flex-wrap gap-2">
                {hidden.map((tile) => {
                  const resolved = modules.find((module) => module.entry.id === tile.id);

                  return (
                    <button
                      key={tile.id}
                      type="button"
                      onClick={() => updateTile(tile.id, { visible: true })}
                      className="inline-flex items-center gap-1.5 rounded-[var(--ds-radius-pill)] border border-[var(--ds-color-border)] px-3 py-1.5 text-[10px] text-[var(--ds-color-text-muted)] transition hover:border-[var(--ds-color-brand)] hover:text-[var(--ds-color-brand)]"
                    >
                      <Eye className="size-3" />
                      {resolved?.module.manifest.name ?? tile.id}
                    </button>
                  );
                })}
              </div>
            </div>
          ) : null}

          <div className="mt-8 flex flex-col items-center justify-between gap-3 rounded-[var(--ds-radius-lg)] border border-dashed border-[var(--ds-color-border)] px-4 py-4 text-center sm:flex-row sm:text-left">
            <p className="text-[11px] leading-5 text-[var(--ds-color-text-muted)]">
              这个首页是 template 的样式层：模块本身通用，尺寸、顺序和内容由这个站点决定。
            </p>
            <div className="flex items-center gap-2 text-[10px] text-[var(--ds-color-text-muted)]">
              <Badge variant="outline">桌面 12 栏</Badge>
              <Badge variant="outline">平板 6 栏</Badge>
              <Badge variant="outline">手机 1 栏</Badge>
            </div>
          </div>
        </div>
      </section>
    </>
  );
}
