import { Badge, Button, defineModule, type TypedModuleProps } from '@dreamsite/baseline';
import {
  AlertTriangle,
  Coins,
  Loader2,
  RefreshCw,
  ShieldCheck,
  TrendingDown,
  Wallet,
} from 'lucide-react';
import { useCallback, useEffect, useId, useState } from 'react';
import { z } from 'zod';
import './styles.css';

const QuotaConfigSchema = z.object({
  title: z.string().default('API 余量'),
  eyebrow: z.string().default('API BALANCE'),
  endpoint: z.string().default('/api/v1/admin/quota'),
  historyEndpoint: z.string().default('/api/v1/admin/quota/history'),
  historyDays: z.number().int().min(1).max(90).default(7),
  showTrend: z.boolean().default(true),
  adminTokenKey: z.string().default('dreamsite.adminToken'),
  refreshSeconds: z.number().int().min(15).max(600).default(60),
  lowThreshold: z.number().min(0).default(5),
  showUsed: z.boolean().default(true),
  footer: z.string().default('数据来自 New API，按当前站点的 AI 凭证查询。'),
});

type QuotaConfig = z.output<typeof QuotaConfigSchema>;
const defaultConfig = QuotaConfigSchema.parse({});

interface QuotaSnapshot {
  source: string;
  remaining: number;
  used: number;
  granted: number;
  unlimited: boolean;
  currency: string;
  quotaPerUnit: number;
  rawRemaining: number;
  rawUsed: number;
  rawGranted: number;
  expiresAt?: string;
  checkedAt: string;
}

interface QuotaHistoryPoint {
  source: string;
  remaining: number;
  used: number;
  granted: number;
  currency: string;
  checkedAt: string;
}

interface QuotaHistoryResponse {
  days: number;
  source?: string;
  points: QuotaHistoryPoint[];
}

function formatMoney(value: number, currency: string): string {
  const symbol = currency === 'USD' ? '$' : currency === 'CNY' ? '¥' : '';

  if (!Number.isFinite(value)) {
    return '-';
  }

  return `${symbol}${value.toFixed(2)}`;
}

function formatTime(value: string): string {
  try {
    return new Intl.DateTimeFormat('zh-CN', {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
    }).format(new Date(value));
  } catch {
    return '-';
  }
}

function formatShortDate(value: string): string {
  try {
    return new Intl.DateTimeFormat('zh-CN', {
      month: '2-digit',
      day: '2-digit',
    }).format(new Date(value));
  } catch {
    return '-';
  }
}

function sampleTrend(points: QuotaHistoryPoint[], max = 48): QuotaHistoryPoint[] {
  const usable = points.filter((point) => Number.isFinite(point.remaining));

  if (usable.length <= max) {
    return usable;
  }

  const step = (usable.length - 1) / (max - 1);
  const sampled: QuotaHistoryPoint[] = [];

  for (let index = 0; index < max; index += 1) {
    const sample = usable[Math.round(index * step)];

    if (sample) {
      sampled.push(sample);
    }
  }

  return sampled;
}

function QuotaTrend({
  points,
  days,
  currency,
}: {
  points: QuotaHistoryPoint[];
  days: number;
  currency: string;
}) {
  const gradientId = `quota-trend-${useId().replace(/[^a-zA-Z0-9_-]/g, '')}`;
  const samples = sampleTrend(points);

  if (samples.length < 2) {
    return (
      <div className="mt-4 rounded-[var(--quota-radius)] border border-dashed border-[var(--quota-line)] px-3 py-3">
        <p className="text-[9px] uppercase tracking-[0.18em] text-[var(--quota-muted)]">
          近 {days} 天余量趋势
        </p>
        <p className="mt-1 text-[11px] leading-5 text-[var(--quota-muted)]">
          已记录 {samples.length} 个采样点。余量每次刷新都会自动留存，稍后就能看到曲线。
        </p>
      </div>
    );
  }

  const width = 100;
  const height = 32;
  const padding = 3;
  const values = samples.map((point) => point.remaining);
  const min = Math.min(...values);
  const max = Math.max(...values);
  const flat = max - min <= 0.0001;
  const range = flat ? 1 : max - min;

  const coords = samples.map((point, index) => ({
    x: (index / (samples.length - 1)) * width,
    y: flat ? height / 2 : padding + (1 - (point.remaining - min) / range) * (height - padding * 2),
  }));

  const line = coords
    .map((coord, index) => `${index === 0 ? 'M' : 'L'}${coord.x.toFixed(2)} ${coord.y.toFixed(2)}`)
    .join(' ');
  const first = samples[0];
  const last = samples[samples.length - 1];
  const lastCoord = coords[coords.length - 1];

  if (!first || !last || !lastCoord) {
    return null;
  }

  const area = `${line} L ${width} ${height} L 0 ${height} Z`;
  const delta = last.remaining - first.remaining;
  const deltaLabel =
    delta < -0.005
      ? `近 ${days} 天消耗 ${formatMoney(Math.abs(delta), currency)}`
      : delta > 0.005
        ? `近 ${days} 天增加 ${formatMoney(delta, currency)}`
        : '近期基本持平';

  return (
    <div className="mt-4 rounded-[var(--quota-radius)] border border-[var(--quota-line)] bg-[var(--quota-soft)] px-3 py-2.5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-[9px] uppercase tracking-[0.18em] text-[var(--quota-muted)]">
          近 {days} 天余量趋势
        </p>
        <span className="inline-flex items-center gap-1 text-[10px] text-[var(--quota-muted)]">
          <TrendingDown className="size-3" />
          {deltaLabel}
        </span>
      </div>

      <svg
        className="mt-2 h-14 w-full"
        viewBox={`0 0 ${width} ${height}`}
        preserveAspectRatio="none"
        role="img"
        aria-label={`近 ${days} 天余量曲线`}
      >
        <defs>
          <linearGradient id={gradientId} x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="var(--quota-accent)" stopOpacity="0.3" />
            <stop offset="100%" stopColor="var(--quota-accent)" stopOpacity="0.02" />
          </linearGradient>
        </defs>
        <path d={area} fill={`url(#${gradientId})`} />
        <path
          d={line}
          fill="none"
          stroke="var(--quota-accent)"
          strokeWidth="1.4"
          strokeLinecap="round"
          strokeLinejoin="round"
          vectorEffect="non-scaling-stroke"
        />
        <circle
          cx={lastCoord.x}
          cy={lastCoord.y}
          r="1.6"
          fill="var(--quota-accent)"
          vectorEffect="non-scaling-stroke"
        />
      </svg>

      <div className="mt-1 flex items-center justify-between text-[9px] text-[var(--quota-muted)]">
        <span>{formatShortDate(first.checkedAt)}</span>
        <span>
          {formatMoney(min, currency)} – {formatMoney(max, currency)}
        </span>
        <span>{formatShortDate(last.checkedAt)}</span>
      </div>
    </div>
  );
}

function QuotaSurface({ config }: { config: QuotaConfig }) {
  const [snapshot, setSnapshot] = useState<QuotaSnapshot | null>(null);
  const [history, setHistory] = useState<QuotaHistoryPoint[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const load = useCallback(async () => {
    const token = sessionStorage.getItem(config.adminTokenKey);
    const siteSlug = localStorage.getItem('dreamsite.siteSlug');
    const headers: Record<string, string> = {};

    if (token) {
      headers['X-Admin-Token'] = token;
    }

    if (siteSlug) {
      headers['X-DS-Site'] = siteSlug;
    }

    setLoading(true);

    try {
      const [response, historyResponse] = await Promise.all([
        fetch(config.endpoint, { headers, credentials: 'include' }),
        fetch(`${config.historyEndpoint}?days=${config.historyDays}`, {
          headers,
          credentials: 'include',
        }).catch(() => null),
      ]);

      if (!response.ok) {
        const payload = (await response.json().catch(() => null)) as {
          error?: { message?: string };
        } | null;
        throw new Error(payload?.error?.message ?? `HTTP ${response.status}`);
      }

      const data = (await response.json()) as QuotaSnapshot;
      setSnapshot(data);
      setError(null);

      if (historyResponse?.ok) {
        const historyData = (await historyResponse.json()) as QuotaHistoryResponse;
        setHistory(Array.isArray(historyData.points) ? historyData.points : []);
      } else {
        setHistory([]);
      }
    } catch (fetchError) {
      setError(fetchError instanceof Error ? fetchError.message : '余量查询失败');
    } finally {
      setLoading(false);
    }
  }, [config.adminTokenKey, config.endpoint, config.historyDays, config.historyEndpoint]);

  useEffect(() => {
    void load();
    const timer = window.setInterval(() => void load(), config.refreshSeconds * 1000);

    return () => window.clearInterval(timer);
  }, [config.refreshSeconds, load]);

  const total =
    snapshot && snapshot.granted > 0
      ? snapshot.granted
      : snapshot
        ? snapshot.remaining + snapshot.used
        : 0;
  const usedPercent =
    snapshot && total > 0 ? Math.min(100, Math.max(0, (snapshot.used / total) * 100)) : 0;
  const low = snapshot != null && !snapshot.unlimited && snapshot.remaining <= config.lowThreshold;

  return (
    <div className="api-quota ds-surface overflow-hidden rounded-[var(--ds-radius-lg)] shadow-[var(--ds-shadow-card)]">
      <div className="flex flex-wrap items-start justify-between gap-3 border-b border-[var(--quota-line)] p-5">
        <div>
          <p className="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-[0.24em] text-[var(--quota-muted)]">
            <Coins className="size-3 text-[var(--quota-accent)]" />
            {config.eyebrow}
          </p>
          <h3 className="ds-display mt-2 text-xl font-semibold text-[var(--quota-ink)]">
            {config.title}
          </h3>
          <p className="mt-1 text-[11px] leading-5 text-[var(--quota-muted)]">
            当前站点 AI 凭证的剩余额度，仅站主可见。
          </p>
        </div>
        <div className="flex items-center gap-2">
          {snapshot ? (
            <Badge variant="outline">
              {snapshot.source === 'account' ? '账户余额' : 'Key 余量'}
            </Badge>
          ) : null}
          <Button
            variant="ghost"
            size="icon"
            className="size-8"
            onClick={() => void load()}
            disabled={loading}
            aria-label="刷新余量"
          >
            {loading ? (
              <Loader2 className="size-4 animate-spin" />
            ) : (
              <RefreshCw className="size-4" />
            )}
          </Button>
        </div>
      </div>

      <div className="p-5">
        {error ? (
          <div className="flex items-start gap-2 rounded-[var(--quota-radius)] border border-[var(--ds-color-danger)]/30 bg-[var(--quota-soft)] px-3 py-3 text-[11px] leading-5 text-[var(--ds-color-danger)]">
            <AlertTriangle className="mt-0.5 size-3.5 shrink-0" />
            <span>{error}</span>
          </div>
        ) : snapshot ? (
          <>
            <div className="flex flex-wrap items-end justify-between gap-3">
              <div>
                <p className="text-[9px] uppercase tracking-[0.2em] text-[var(--quota-muted)]">
                  剩余额度
                </p>
                <p className="ds-display mt-1 text-3xl font-semibold text-[var(--quota-ink)]">
                  {snapshot.unlimited ? '无限' : formatMoney(snapshot.remaining, snapshot.currency)}
                </p>
                {low ? (
                  <p className="mt-1 inline-flex items-center gap-1 text-[10px] text-[var(--ds-color-warning)]">
                    <AlertTriangle className="size-3" />
                    余量偏低，建议及时充值
                  </p>
                ) : (
                  <p className="mt-1 inline-flex items-center gap-1 text-[10px] text-[var(--ds-color-success)]">
                    <ShieldCheck className="size-3" />
                    余量正常
                  </p>
                )}
              </div>
              <div className="text-right text-[10px] text-[var(--quota-muted)]">
                <p>更新于 {formatTime(snapshot.checkedAt)}</p>
                {snapshot.expiresAt ? (
                  <p className="mt-1">Key 到期 {formatTime(snapshot.expiresAt)}</p>
                ) : null}
              </div>
            </div>

            <div className="mt-4 h-2 overflow-hidden rounded-full bg-[var(--quota-soft)]">
              <div
                className="h-full rounded-full bg-[var(--quota-accent)] transition-all"
                style={{ width: `${usedPercent}%` }}
              />
            </div>

            <div className="mt-3 grid grid-cols-3 gap-2 text-center">
              <div className="rounded-[var(--quota-radius)] bg-[var(--quota-soft)] px-2 py-2">
                <p className="text-[9px] uppercase tracking-[0.16em] text-[var(--quota-muted)]">
                  剩余
                </p>
                <p className="mt-0.5 text-xs font-medium text-[var(--quota-ink)]">
                  {snapshot.unlimited ? '∞' : formatMoney(snapshot.remaining, snapshot.currency)}
                </p>
              </div>
              <div className="rounded-[var(--quota-radius)] bg-[var(--quota-soft)] px-2 py-2">
                <p className="text-[9px] uppercase tracking-[0.16em] text-[var(--quota-muted)]">
                  已用
                </p>
                <p className="mt-0.5 text-xs font-medium text-[var(--quota-ink)]">
                  {formatMoney(snapshot.used, snapshot.currency)}
                </p>
              </div>
              <div className="rounded-[var(--quota-radius)] bg-[var(--quota-soft)] px-2 py-2">
                <p className="text-[9px] uppercase tracking-[0.16em] text-[var(--quota-muted)]">
                  总额
                </p>
                <p className="mt-0.5 text-xs font-medium text-[var(--quota-ink)]">
                  {snapshot.unlimited ? '∞' : formatMoney(total, snapshot.currency)}
                </p>
              </div>
            </div>

            {config.showTrend ? (
              <QuotaTrend points={history} days={config.historyDays} currency={snapshot.currency} />
            ) : null}
          </>
        ) : (
          <div className="flex items-center gap-2 text-[11px] text-[var(--quota-muted)]">
            <Loader2 className="size-3.5 animate-spin" />
            正在查询 API 余量…
          </div>
        )}
      </div>

      <div className="flex flex-wrap items-center justify-between gap-2 border-t border-[var(--quota-line)] px-4 py-2.5 text-[10px] text-[var(--quota-muted)]">
        <span className="inline-flex items-center gap-1">
          <Wallet className="size-3" />
          {config.footer}
        </span>
        <span>每 {config.refreshSeconds}s 自动刷新</span>
      </div>
    </div>
  );
}

function QuotaModule({ config }: TypedModuleProps<QuotaConfig>) {
  return <QuotaSurface config={config} />;
}

function QuotaPage({ config }: TypedModuleProps<QuotaConfig>) {
  return (
    <div className="mx-auto max-w-3xl">
      <QuotaSurface config={config} />
    </div>
  );
}

export const quotaModule = defineModule<QuotaConfig>({
  manifest: {
    id: 'api-quota',
    name: 'API 余量',
    version: '1.0.0',
    apiVersion: 1,
    minBaseline: '>=0.1.0',
    category: 'system',
    description: '显示当前站点绑定 New API Key 的剩余额度、已用额度与低余额提醒。',
    icon: 'coins',
    slots: ['grid', 'main', 'aside'],
    sizes: ['sm', 'md', 'full'],
    routes: [{ path: '/quota', label: 'API 余量' }],
    capabilities: ['admin:quota'],
    permissions: ['data:admin'],
    configSchema: QuotaConfigSchema,
    defaultConfig,
    data: {
      collections: [],
      exportable: false,
      deleteOnUninstall: false,
    },
  },
  Component: QuotaModule,
  Page: QuotaPage,
});

export type { QuotaConfig };
export { QuotaConfigSchema };
