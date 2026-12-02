import { Button, cn, PageFrame } from '@dreamsite/baseline';
import { CheckCircle2, Loader2, LogIn, ShieldCheck, UserPlus, XCircle } from 'lucide-react';
import { type FormEvent, useEffect, useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import {
  type AuthSession,
  fetchOAuthProviders,
  firstSiteSlug,
  getCurrentSite,
  login,
  type OAuthProvider,
  register,
  setCurrentSite,
} from '../lib/api';

const API_BASE = import.meta.env.VITE_API_BASE ?? '';

const fieldClass =
  'mt-1.5 w-full rounded-[var(--ds-radius-md)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg)] px-3 py-2.5 text-sm text-[var(--ds-color-text)] outline-none transition placeholder:text-[var(--ds-color-text-muted)] focus:border-[var(--ds-color-brand)]';

type Mode = 'login' | 'register';
type Status = { tone: 'info' | 'success' | 'error'; text: string } | null;

export function AuthPage({ mode }: { mode: Mode }) {
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [displayName, setDisplayName] = useState('');
  const [status, setStatus] = useState<Status>(null);
  const [loading, setLoading] = useState(false);
  const [actionUrl, setActionUrl] = useState('');
  const [providers, setProviders] = useState<OAuthProvider[]>([]);

  const isRegister = mode === 'register';
  const next = params.get('next') || '/manage';

  useEffect(() => {
    void fetchOAuthProviders().then(setProviders);
  }, []);

  useEffect(() => {
    const oauth = params.get('oauth');

    if (oauth === 'success') {
      setStatus({ tone: 'success', text: 'OAuth 登录成功。' });
    } else if (oauth === 'error') {
      setStatus({ tone: 'error', text: params.get('message') ?? 'OAuth 登录失败' });
    }
  }, [params]);

  function finish(session: AuthSession) {
    const slug = getCurrentSite() || firstSiteSlug(session);

    if (slug) {
      setCurrentSite(slug);
    }

    navigate(next, { replace: true });
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading(true);
    setStatus(null);

    try {
      const session = isRegister
        ? await register(email, password, displayName)
        : await login(email, password);

      if (isRegister && session.actionUrl) {
        setActionUrl(session.actionUrl);
        setStatus({
          tone: 'success',
          text: '账号已创建。开发环境未配置 SMTP，请用下面的链接验证邮箱。',
        });
        setLoading(false);
        return;
      }

      setStatus({
        tone: 'success',
        text: isRegister ? '账号已创建，正在进入站点。' : '登录成功，正在进入站点。',
      });
      finish(session);
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '操作失败' });
      setLoading(false);
    }
  }

  function fillDemo() {
    setEmail('demo@dreamsite.local');
    setPassword('dreamsite123');
    setStatus({ tone: 'info', text: '已填入演示账号，点击登录即可。' });
  }

  return (
    <PageFrame
      eyebrow={isRegister ? 'CREATE ACCOUNT' : 'WELCOME BACK'}
      title={isRegister ? '创建你的 DreamSite 账号' : '登录 DreamSite'}
      description="登录后可以管理自己的站点、切换站点、编辑身份与 AI 配置。支持邮箱密码、GitHub / Google OAuth、邮箱验证与找回密码。"
    >
      <div className="mx-auto grid max-w-4xl gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
        <form onSubmit={submit} className="ds-surface rounded-[var(--ds-radius-lg)] p-5 sm:p-7">
          <div className="flex items-center gap-2">
            <span className="flex size-9 items-center justify-center rounded-full bg-[var(--ds-color-brand)]/10 text-[var(--ds-color-brand)]">
              {isRegister ? <UserPlus className="size-4" /> : <LogIn className="size-4" />}
            </span>
            <div>
              <h2 className="ds-display text-lg font-semibold text-[var(--ds-color-text)]">
                {isRegister ? '注册' : '登录'}
              </h2>
              <p className="text-[10px] text-[var(--ds-color-text-muted)]">
                一个账号可以拥有多个站点
              </p>
            </div>
          </div>

          <div className="mt-5 space-y-4">
            {isRegister ? (
              <label className="block text-xs text-[var(--ds-color-text-muted)]">
                显示名
                <input
                  className={fieldClass}
                  value={displayName}
                  onChange={(event) => setDisplayName(event.target.value)}
                  placeholder="例如：兔兔"
                  autoComplete="nickname"
                />
              </label>
            ) : null}

            <label className="block text-xs text-[var(--ds-color-text-muted)]">
              邮箱
              <input
                className={fieldClass}
                type="email"
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                placeholder="you@example.com"
                autoComplete="email"
                required
              />
            </label>

            <label className="block text-xs text-[var(--ds-color-text-muted)]">
              密码
              <input
                className={fieldClass}
                type="password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                placeholder={isRegister ? '至少 8 位' : '输入密码'}
                autoComplete={isRegister ? 'new-password' : 'current-password'}
                required
              />
            </label>

            {!isRegister ? (
              <p className="text-right text-[10px]">
                <Link
                  className="text-[var(--ds-color-brand)] hover:underline"
                  to="/forgot-password"
                >
                  忘记密码？
                </Link>
              </p>
            ) : null}

            {providers.length > 0 ? (
              <div className="space-y-2 border-t border-dashed border-[var(--ds-color-border)] pt-4">
                <p className="text-center text-[10px] uppercase tracking-[0.2em] text-[var(--ds-color-text-muted)]">
                  或使用 OAuth 登录
                </p>
                <div className="grid gap-2">
                  {providers.map((provider) => (
                    <a
                      key={provider.provider}
                      href={`${API_BASE}/api/v1/auth/oauth/${provider.provider}/start`}
                      className="inline-flex w-full items-center justify-center gap-2 rounded-[var(--ds-radius-md)] border border-[var(--ds-color-border)] px-3 py-2.5 text-xs text-[var(--ds-color-text)] transition hover:border-[var(--ds-color-brand)] hover:text-[var(--ds-color-brand)]"
                    >
                      <ShieldCheck className="size-4" />
                      使用 {provider.label} 登录
                    </a>
                  ))}
                </div>
              </div>
            ) : null}
          </div>

          {status ? (
            <div
              className={cn(
                'mt-5 flex items-start gap-2 rounded-[var(--ds-radius-md)] border px-3 py-2.5 text-[11px] leading-5',
                status.tone === 'success' &&
                  'border-[var(--ds-color-success)]/30 text-[var(--ds-color-success)]',
                status.tone === 'error' &&
                  'border-[var(--ds-color-danger)]/30 text-[var(--ds-color-danger)]',
                status.tone === 'info' &&
                  'border-[var(--ds-color-border)] text-[var(--ds-color-text-muted)]',
              )}
            >
              {status.tone === 'success' ? (
                <CheckCircle2 className="mt-0.5 size-3.5 shrink-0" />
              ) : status.tone === 'error' ? (
                <XCircle className="mt-0.5 size-3.5 shrink-0" />
              ) : (
                <ShieldCheck className="mt-0.5 size-3.5 shrink-0" />
              )}
              <span>
                {status.text}
                {actionUrl ? (
                  <>
                    {' '}
                    <a className="underline" href={actionUrl}>
                      打开验证链接
                    </a>
                  </>
                ) : null}
              </span>
            </div>
          ) : null}

          {actionUrl ? (
            <Button
              type="button"
              variant="outline"
              className="mt-3"
              onClick={() => {
                setActionUrl('');
                window.location.assign('/manage');
              }}
            >
              稍后验证，先进入站点
            </Button>
          ) : null}

          <div className="mt-6 flex flex-wrap gap-2 border-t border-[var(--ds-color-border)] pt-5">
            <Button type="submit" disabled={loading}>
              {loading ? (
                <Loader2 className="size-4 animate-spin" />
              ) : isRegister ? (
                <UserPlus className="size-4" />
              ) : (
                <LogIn className="size-4" />
              )}
              {isRegister ? '创建账号' : '登录'}
            </Button>
            <Button type="button" variant="ghost" onClick={fillDemo} disabled={loading}>
              填入演示账号
            </Button>
          </div>

          <p className="mt-4 text-[11px] text-[var(--ds-color-text-muted)]">
            {isRegister ? '已经有账号？' : '还没有账号？'}
            <Link
              className="ml-1 text-[var(--ds-color-brand)] hover:underline"
              to={isRegister ? '/login' : '/register'}
            >
              {isRegister ? '去登录' : '去注册'}
            </Link>
          </p>
        </form>

        <div className="space-y-4">
          <div className="ds-surface rounded-[var(--ds-radius-lg)] p-5">
            <p className="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-[0.24em] text-[var(--ds-color-text-muted)]">
              <ShieldCheck className="size-3 text-[var(--ds-color-brand)]" />
              DEMO ACCOUNT
            </p>
            <p className="mt-3 text-[11px] leading-6 text-[var(--ds-color-text-muted)]">
              开发环境会自动创建演示账号，包含「汪汪狗狗屋」和「草莓花园」两个站点。
            </p>
            <dl className="mt-3 space-y-2 text-[11px]">
              <div className="flex justify-between gap-3">
                <dt className="text-[var(--ds-color-text-muted)]">邮箱</dt>
                <dd className="font-mono text-[var(--ds-color-text)]">demo@dreamsite.local</dd>
              </div>
              <div className="flex justify-between gap-3">
                <dt className="text-[var(--ds-color-text-muted)]">密码</dt>
                <dd className="font-mono text-[var(--ds-color-text)]">dreamsite123</dd>
              </div>
            </dl>
          </div>

          <div className="ds-surface rounded-[var(--ds-radius-lg)] border border-dashed border-[var(--ds-color-border)] p-5">
            <p className="text-[11px] font-medium text-[var(--ds-color-text)]">当前 MVP 边界</p>
            <ul className="mt-2 space-y-1.5 text-[10px] leading-5 text-[var(--ds-color-text-muted)]">
              <li>· 邮箱密码 / GitHub / Google 登录</li>
              <li>· HttpOnly Cookie 会话，30 天有效</li>
              <li>· 站点成员权限，当前只使用 owner</li>
              <li>· 邮箱验证、找回密码与登录限流</li>
            </ul>
          </div>
        </div>
      </div>
    </PageFrame>
  );
}
