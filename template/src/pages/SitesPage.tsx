import { Badge, Button, cn, PageFrame } from '@dreamsite/baseline';
import { Building2, CheckCircle2, Loader2, LogOut, Plus, RefreshCw } from 'lucide-react';
import { type FormEvent, useCallback, useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import {
  type AuthSession,
  type AuthSite,
  createSite,
  fetchSession,
  firstSiteSlug,
  getCurrentSite,
  logout,
  setCurrentSite,
} from '../lib/api';

const fieldClass =
  'mt-1.5 w-full rounded-[var(--ds-radius-md)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg)] px-3 py-2.5 text-sm text-[var(--ds-color-text)] outline-none transition placeholder:text-[var(--ds-color-text-muted)] focus:border-[var(--ds-color-brand)]';

export function SitesPage() {
  const navigate = useNavigate();
  const [session, setSession] = useState<AuthSession | null>(null);
  const [loading, setLoading] = useState<'load' | 'create' | 'logout' | null>('load');
  const [name, setName] = useState('');
  const [slug, setSlug] = useState('');
  const [message, setMessage] = useState<{ tone: 'success' | 'error'; text: string } | null>(null);
  const [currentSlug, setCurrentSlugState] = useState(getCurrentSite());

  const load = useCallback(async () => {
    setLoading('load');
    const data = await fetchSession();
    setSession(data);
    setLoading(null);

    if (data && !getCurrentSite()) {
      const slugValue = firstSiteSlug(data);
      setCurrentSite(slugValue);
      setCurrentSlugState(slugValue);
    }
  }, []);

  // biome-ignore lint/correctness/useExhaustiveDependencies: load once on mount
  useEffect(() => {
    void load();
  }, []);

  function enter(site: AuthSite) {
    setCurrentSite(site.slug);
    setCurrentSlugState(site.slug);
    navigate('/manage');
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading('create');
    setMessage(null);

    try {
      const data = await createSite(name, slug);
      setSession((previous) => (previous ? { ...previous, sites: data.sites } : previous));
      setName('');
      setSlug('');
      setCurrentSite(data.site.slug);
      setCurrentSlugState(data.site.slug);
      setMessage({ tone: 'success', text: `站点「${data.site.name}」已创建。` });
    } catch (error) {
      setMessage({ tone: 'error', text: error instanceof Error ? error.message : '创建失败' });
    } finally {
      setLoading(null);
    }
  }

  async function signOut() {
    setLoading('logout');
    await logout();
    setSession(null);
    setCurrentSlugState('');
    setLoading(null);
  }

  if (loading === 'load' && !session) {
    return (
      <PageFrame eyebrow="ACCOUNT" title="我的站点">
        <div className="flex items-center gap-2 text-sm text-[var(--ds-color-text-muted)]">
          <Loader2 className="size-4 animate-spin" />
          正在读取账号…
        </div>
      </PageFrame>
    );
  }

  if (!session) {
    return (
      <PageFrame eyebrow="ACCOUNT" title="登录后管理你的站点">
        <div className="ds-surface mx-auto max-w-xl rounded-[var(--ds-radius-lg)] p-6 text-center">
          <p className="text-sm text-[var(--ds-color-text-muted)]">
            还没有登录。登录后可以创建多个站点，并在它们之间切换。
          </p>
          <div className="mt-5 flex justify-center gap-2">
            <Link to="/login?next=/sites">
              <Button>去登录</Button>
            </Link>
            <Link to="/register?next=/sites">
              <Button variant="outline">注册账号</Button>
            </Link>
          </div>
        </div>
      </PageFrame>
    );
  }

  return (
    <PageFrame
      eyebrow="ACCOUNT"
      title={`${session.user.displayName} 的站点`}
      description="一个账号可以拥有多个 DreamSite 站点。选择站点进入管理，或创建一个新的站点。"
    >
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1.3fr)_minmax(300px,0.7fr)]">
        <div className="space-y-3">
          {session.sites.map((site) => {
            const active = site.slug === currentSlug;

            return (
              <div
                key={site.id}
                className={cn(
                  'ds-surface flex flex-wrap items-center justify-between gap-3 rounded-[var(--ds-radius-lg)] p-5',
                  active && 'border border-[var(--ds-color-brand)]/40',
                )}
              >
                <div className="flex min-w-0 items-center gap-3">
                  <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-[var(--ds-color-brand)]/10 text-[var(--ds-color-brand)]">
                    <Building2 className="size-4" />
                  </span>
                  <div className="min-w-0">
                    <p className="truncate text-sm font-medium text-[var(--ds-color-text)]">
                      {site.name}
                    </p>
                    <p className="truncate font-mono text-[10px] text-[var(--ds-color-text-muted)]">
                      /{site.slug}
                    </p>
                  </div>
                </div>

                <div className="flex items-center gap-2">
                  <Badge variant={active ? 'success' : 'outline'}>
                    {active ? '当前站点' : site.role}
                  </Badge>
                  <Button
                    size="sm"
                    variant={active ? 'outline' : 'primary'}
                    onClick={() => enter(site)}
                  >
                    {active ? '继续管理' : '切换并管理'}
                  </Button>
                </div>
              </div>
            );
          })}

          {session.sites.length === 0 ? (
            <div className="ds-surface rounded-[var(--ds-radius-lg)] p-6 text-sm text-[var(--ds-color-text-muted)]">
              还没有站点，先在右侧创建一个。
            </div>
          ) : null}
        </div>

        <div className="space-y-4">
          <form onSubmit={submit} className="ds-surface rounded-[var(--ds-radius-lg)] p-5">
            <p className="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-[0.24em] text-[var(--ds-color-text-muted)]">
              <Plus className="size-3 text-[var(--ds-color-brand)]" />
              NEW SITE
            </p>
            <h2 className="ds-display mt-2 text-lg font-semibold text-[var(--ds-color-text)]">
              创建站点
            </h2>

            <label className="mt-4 block text-xs text-[var(--ds-color-text-muted)]">
              站点名称
              <input
                className={fieldClass}
                value={name}
                onChange={(event) => setName(event.target.value)}
                placeholder="例如：月光花园"
                required
              />
            </label>

            <label className="mt-3 block text-xs text-[var(--ds-color-text-muted)]">
              站点地址（可选）
              <input
                className={fieldClass}
                value={slug}
                onChange={(event) => setSlug(event.target.value)}
                placeholder="moon-garden"
              />
              <span className="mt-1 block text-[10px] leading-5 text-[var(--ds-color-text-muted)]">
                3–40 位小写字母、数字或连字符；留空自动生成。
              </span>
            </label>

            {message ? (
              <p
                className={cn(
                  'mt-3 text-[11px]',
                  message.tone === 'success'
                    ? 'text-[var(--ds-color-success)]'
                    : 'text-[var(--ds-color-danger)]',
                )}
              >
                {message.text}
              </p>
            ) : null}

            <div className="mt-5 flex flex-wrap gap-2">
              <Button type="submit" disabled={loading !== null}>
                {loading === 'create' ? (
                  <Loader2 className="size-4 animate-spin" />
                ) : (
                  <Plus className="size-4" />
                )}
                创建站点
              </Button>
              <Button type="button" variant="ghost" onClick={load} disabled={loading !== null}>
                {loading === 'load' ? (
                  <Loader2 className="size-4 animate-spin" />
                ) : (
                  <RefreshCw className="size-4" />
                )}
                刷新
              </Button>
            </div>
          </form>

          <div className="ds-surface rounded-[var(--ds-radius-lg)] p-5">
            <p className="text-[11px] font-medium text-[var(--ds-color-text)]">账号</p>
            <p className="mt-2 text-[11px] text-[var(--ds-color-text-muted)]">
              {session.user.email}
            </p>
            <div className="mt-3 flex flex-wrap gap-2">
              <Button
                variant="outline"
                size="sm"
                onClick={() => {
                  const slugValue = getCurrentSite() || firstSiteSlug(session);
                  if (slugValue) {
                    setCurrentSite(slugValue);
                  }
                  navigate('/manage');
                }}
              >
                <CheckCircle2 className="size-3.5" />
                进入当前站点管理
              </Button>
              <Button variant="ghost" size="sm" onClick={signOut} disabled={loading !== null}>
                {loading === 'logout' ? (
                  <Loader2 className="size-3.5 animate-spin" />
                ) : (
                  <LogOut className="size-3.5" />
                )}
                退出登录
              </Button>
            </div>
          </div>
        </div>
      </div>
    </PageFrame>
  );
}
