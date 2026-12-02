import { Badge, Button, cn } from '@dreamsite/baseline';
import {
  CheckCircle2,
  Loader2,
  Mail,
  RefreshCw,
  Save,
  ServerCog,
  ShieldCheck,
  XCircle,
} from 'lucide-react';
import { type FormEvent, useCallback, useEffect, useState } from 'react';

const API_BASE = import.meta.env.VITE_API_BASE ?? '';
const PLATFORM_TOKEN_KEY = 'dreamsite.platformToken';

interface SystemSettings {
  smtpHost: string;
  smtpPort: string;
  smtpUsername: string;
  hasSmtpPassword: boolean;
  smtpFrom: string;
  publicBaseUrl: string;
  webBaseUrl: string;
  emailVerificationEnabled: boolean;
  githubEnabled: boolean;
  githubClientId: string;
  hasGithubSecret: boolean;
  googleEnabled: boolean;
  googleClientId: string;
  hasGoogleSecret: boolean;
  authRateLimit: number;
  authRateWindowSeconds: number;
  updatedAt: string;
  configured: boolean;
}

type Status = { tone: 'info' | 'success' | 'error'; text: string } | null;

const fieldClass =
  'mt-1.5 w-full rounded-[var(--ds-radius-md)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg)] px-3 py-2.5 text-sm text-[var(--ds-color-text)] outline-none transition placeholder:text-[var(--ds-color-text-muted)] focus:border-[var(--ds-color-brand)]';

async function readError(response: Response): Promise<string> {
  try {
    const data = (await response.json()) as { error?: { message?: string }; message?: string };
    return data.error?.message ?? data.message ?? `HTTP ${response.status}`;
  } catch {
    return `HTTP ${response.status}`;
  }
}

export function SystemSettingsPanel() {
  const [token, setToken] = useState(() => {
    if (typeof window === 'undefined') {
      return '';
    }

    return (
      sessionStorage.getItem(PLATFORM_TOKEN_KEY) ?? (import.meta.env.DEV ? 'dev-admin-token' : '')
    );
  });
  const [smtpHost, setSmtpHost] = useState('');
  const [smtpPort, setSmtpPort] = useState('587');
  const [smtpUsername, setSmtpUsername] = useState('');
  const [smtpPassword, setSmtpPassword] = useState('');
  const [clearSmtpPassword, setClearSmtpPassword] = useState(false);
  const [smtpFrom, setSmtpFrom] = useState('');
  const [publicBaseUrl, setPublicBaseUrl] = useState('');
  const [webBaseUrl, setWebBaseUrl] = useState('');
  const [emailVerificationEnabled, setEmailVerificationEnabled] = useState(true);
  const [githubEnabled, setGithubEnabled] = useState(false);
  const [githubClientId, setGithubClientId] = useState('');
  const [githubClientSecret, setGithubClientSecret] = useState('');
  const [clearGithubSecret, setClearGithubSecret] = useState(false);
  const [googleEnabled, setGoogleEnabled] = useState(false);
  const [googleClientId, setGoogleClientId] = useState('');
  const [googleClientSecret, setGoogleClientSecret] = useState('');
  const [clearGoogleSecret, setClearGoogleSecret] = useState(false);
  const [authRateLimit, setAuthRateLimit] = useState(20);
  const [authRateWindowSeconds, setAuthRateWindowSeconds] = useState(60);
  const [current, setCurrent] = useState<SystemSettings | null>(null);
  const [testTo, setTestTo] = useState('');
  const [status, setStatus] = useState<Status>(null);
  const [loading, setLoading] = useState<'load' | 'save' | 'test' | null>(null);

  const request = useCallback(
    async (path: string, init?: RequestInit) => {
      const response = await fetch(`${API_BASE}${path}`, {
        ...init,
        headers: {
          'content-type': 'application/json',
          'X-Admin-Token': token,
          ...init?.headers,
        },
      });

      if (!response.ok) {
        throw new Error(await readError(response));
      }

      return (await response.json()) as unknown;
    },
    [token],
  );

  const load = useCallback(async () => {
    setLoading('load');
    setStatus(null);

    try {
      sessionStorage.setItem(PLATFORM_TOKEN_KEY, token);
      const data = (await request('/api/v1/admin/system')) as SystemSettings;
      setCurrent(data);
      setSmtpHost(data.smtpHost || '');
      setSmtpPort(data.smtpPort || '587');
      setSmtpUsername(data.smtpUsername || '');
      setSmtpFrom(data.smtpFrom || '');
      setPublicBaseUrl(data.publicBaseUrl || '');
      setWebBaseUrl(data.webBaseUrl || '');
      setEmailVerificationEnabled(data.emailVerificationEnabled);
      setGithubEnabled(data.githubEnabled);
      setGithubClientId(data.githubClientId || '');
      setGoogleEnabled(data.googleEnabled);
      setGoogleClientId(data.googleClientId || '');
      setAuthRateLimit(data.authRateLimit || 20);
      setAuthRateWindowSeconds(data.authRateWindowSeconds || 60);
      setSmtpPassword('');
      setClearSmtpPassword(false);
      setStatus({ tone: 'success', text: '已读取平台设置。' });
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '读取失败' });
    } finally {
      setLoading(null);
    }
  }, [request, token]);

  // biome-ignore lint/correctness/useExhaustiveDependencies: load once with the initial platform token
  useEffect(() => {
    void load();
  }, []);

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading('save');
    setStatus(null);

    try {
      sessionStorage.setItem(PLATFORM_TOKEN_KEY, token);
      const data = (await request('/api/v1/admin/system', {
        method: 'PUT',
        body: JSON.stringify({
          smtpHost,
          smtpPort,
          smtpUsername,
          smtpPassword,
          clearSmtpPassword,
          smtpFrom,
          publicBaseUrl,
          webBaseUrl,
          emailVerificationEnabled,
          githubEnabled,
          githubClientId,
          githubClientSecret,
          clearGithubSecret,
          googleEnabled,
          googleClientId,
          googleClientSecret,
          clearGoogleSecret,
          authRateLimit,
          authRateWindowSeconds,
        }),
      })) as SystemSettings;

      setCurrent(data);
      setSmtpPassword('');
      setClearSmtpPassword(false);
      setGithubClientSecret('');
      setClearGithubSecret(false);
      setGoogleClientSecret('');
      setClearGoogleSecret(false);
      setStatus({ tone: 'success', text: '平台设置已保存。' });
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '保存失败' });
    } finally {
      setLoading(null);
    }
  }

  async function testEmail() {
    setLoading('test');
    setStatus(null);

    try {
      sessionStorage.setItem(PLATFORM_TOKEN_KEY, token);
      const data = (await request('/api/v1/admin/system/test-email', {
        method: 'POST',
        body: JSON.stringify({ to: testTo }),
      })) as { ok: boolean; error?: string };

      if (data.ok) {
        setStatus({ tone: 'success', text: '测试邮件已发送。' });
      } else {
        setStatus({ tone: 'error', text: data.error ?? '发送失败' });
      }
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '发送失败' });
    } finally {
      setLoading(null);
    }
  }

  return (
    <form onSubmit={save} className="ds-surface mt-6 rounded-[var(--ds-radius-lg)] p-5 sm:p-7">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p className="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-[0.24em] text-[var(--ds-color-text-muted)]">
            <ServerCog className="size-3 text-[var(--ds-color-brand)]" />
            PLATFORM
          </p>
          <h2 className="ds-display mt-2 text-lg font-semibold text-[var(--ds-color-text)]">
            系统设置
          </h2>
          <p className="mt-1 text-[11px] leading-5 text-[var(--ds-color-text-muted)]">
            平台级
            SMTP、公开地址与邮箱验证开关。需要平台管理令牌，保存后立即用于注册验证、找回密码和低余额邮件通知。
          </p>
        </div>
        <Badge variant={current?.configured ? 'success' : 'outline'}>
          {current?.configured ? '已配置' : '未配置'}
        </Badge>
      </div>

      <div className="mt-5 grid gap-4 sm:grid-cols-2">
        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          平台管理令牌
          <input
            className={fieldClass}
            type="password"
            value={token}
            onChange={(event) => setToken(event.target.value)}
            placeholder="DS_ADMIN_TOKEN"
            autoComplete="off"
          />
        </label>

        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          SMTP 主机
          <input
            className={fieldClass}
            value={smtpHost}
            onChange={(event) => setSmtpHost(event.target.value)}
            placeholder="smtp.example.com"
          />
        </label>

        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          SMTP 端口
          <input
            className={fieldClass}
            value={smtpPort}
            onChange={(event) => setSmtpPort(event.target.value)}
            placeholder="587"
          />
        </label>

        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          SMTP 用户名
          <input
            className={fieldClass}
            value={smtpUsername}
            onChange={(event) => setSmtpUsername(event.target.value)}
            placeholder="mailer@example.com"
            autoComplete="off"
          />
        </label>

        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          SMTP 密码
          <input
            className={fieldClass}
            type="password"
            value={smtpPassword}
            onChange={(event) => setSmtpPassword(event.target.value)}
            placeholder={current?.hasSmtpPassword ? '已保存，留空保持不变' : 'SMTP 密码'}
            autoComplete="new-password"
          />
        </label>

        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          发件人
          <input
            className={fieldClass}
            value={smtpFrom}
            onChange={(event) => setSmtpFrom(event.target.value)}
            placeholder="dreamsite@example.com"
          />
        </label>

        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          Public API 地址
          <input
            className={fieldClass}
            value={publicBaseUrl}
            onChange={(event) => setPublicBaseUrl(event.target.value)}
            placeholder="https://api.example.com"
          />
        </label>

        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          Web 前端地址
          <input
            className={fieldClass}
            value={webBaseUrl}
            onChange={(event) => setWebBaseUrl(event.target.value)}
            placeholder="https://dreamsite.example.com"
          />
        </label>
      </div>

      {current?.hasSmtpPassword ? (
        <label className="mt-3 inline-flex items-center gap-2 text-[11px] text-[var(--ds-color-text-muted)]">
          <input
            type="checkbox"
            checked={clearSmtpPassword}
            onChange={(event) => setClearSmtpPassword(event.target.checked)}
            className="size-3.5 accent-[var(--ds-color-brand)]"
          />
          清除已保存的 SMTP 密码
        </label>
      ) : null}

      <label className="mt-4 inline-flex items-center gap-2 text-[11px] text-[var(--ds-color-text)]">
        <input
          type="checkbox"
          checked={emailVerificationEnabled}
          onChange={(event) => setEmailVerificationEnabled(event.target.checked)}
          className="size-3.5 accent-[var(--ds-color-brand)]"
        />
        启用邮箱验证流程
      </label>

      <div className="mt-5 rounded-[var(--ds-radius-md)] border border-dashed border-[var(--ds-color-border)] p-3">
        <p className="text-[11px] font-medium text-[var(--ds-color-text)]">OAuth 登录</p>
        <p className="mt-1 text-[10px] leading-5 text-[var(--ds-color-text-muted)]">
          在 GitHub / Google 创建 OAuth App，回调地址填写 `Public API 地址 +
          /api/v1/auth/oauth/github/callback` 或 `/api/v1/auth/oauth/google/callback`。Client Secret
          加密保存。
        </p>

        <div className="mt-3 grid gap-3 sm:grid-cols-2">
          <div className="rounded-[var(--ds-radius-md)] bg-[var(--ds-color-bg)] p-3">
            <label className="inline-flex items-center gap-2 text-[11px] text-[var(--ds-color-text)]">
              <input
                type="checkbox"
                checked={githubEnabled}
                onChange={(event) => setGithubEnabled(event.target.checked)}
                className="size-3.5 accent-[var(--ds-color-brand)]"
              />
              启用 GitHub 登录
            </label>
            <label className="mt-3 block text-xs text-[var(--ds-color-text-muted)]">
              GitHub Client ID
              <input
                className={fieldClass}
                value={githubClientId}
                onChange={(event) => setGithubClientId(event.target.value)}
                placeholder="Iv1...."
              />
            </label>
            <label className="mt-3 block text-xs text-[var(--ds-color-text-muted)]">
              GitHub Client Secret
              <input
                className={fieldClass}
                type="password"
                value={githubClientSecret}
                onChange={(event) => setGithubClientSecret(event.target.value)}
                placeholder={current?.hasGithubSecret ? '已保存，留空保持不变' : 'Client Secret'}
                autoComplete="new-password"
              />
            </label>
            {current?.hasGithubSecret ? (
              <label className="mt-2 inline-flex items-center gap-2 text-[10px] text-[var(--ds-color-text-muted)]">
                <input
                  type="checkbox"
                  checked={clearGithubSecret}
                  onChange={(event) => setClearGithubSecret(event.target.checked)}
                  className="size-3.5 accent-[var(--ds-color-brand)]"
                />
                清除 GitHub Secret
              </label>
            ) : null}
          </div>

          <div className="rounded-[var(--ds-radius-md)] bg-[var(--ds-color-bg)] p-3">
            <label className="inline-flex items-center gap-2 text-[11px] text-[var(--ds-color-text)]">
              <input
                type="checkbox"
                checked={googleEnabled}
                onChange={(event) => setGoogleEnabled(event.target.checked)}
                className="size-3.5 accent-[var(--ds-color-brand)]"
              />
              启用 Google 登录
            </label>
            <label className="mt-3 block text-xs text-[var(--ds-color-text-muted)]">
              Google Client ID
              <input
                className={fieldClass}
                value={googleClientId}
                onChange={(event) => setGoogleClientId(event.target.value)}
                placeholder="....apps.googleusercontent.com"
              />
            </label>
            <label className="mt-3 block text-xs text-[var(--ds-color-text-muted)]">
              Google Client Secret
              <input
                className={fieldClass}
                type="password"
                value={googleClientSecret}
                onChange={(event) => setGoogleClientSecret(event.target.value)}
                placeholder={current?.hasGoogleSecret ? '已保存，留空保持不变' : 'Client Secret'}
                autoComplete="new-password"
              />
            </label>
            {current?.hasGoogleSecret ? (
              <label className="mt-2 inline-flex items-center gap-2 text-[10px] text-[var(--ds-color-text-muted)]">
                <input
                  type="checkbox"
                  checked={clearGoogleSecret}
                  onChange={(event) => setClearGoogleSecret(event.target.checked)}
                  className="size-3.5 accent-[var(--ds-color-brand)]"
                />
                清除 Google Secret
              </label>
            ) : null}
          </div>
        </div>
      </div>

      <div className="mt-5 grid gap-4 sm:grid-cols-2">
        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          登录限流次数
          <input
            className={fieldClass}
            type="number"
            min={1}
            max={1000}
            value={authRateLimit}
            onChange={(event) => setAuthRateLimit(Number(event.target.value))}
          />
        </label>
        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          限流窗口（秒）
          <input
            className={fieldClass}
            type="number"
            min={10}
            max={3600}
            value={authRateWindowSeconds}
            onChange={(event) => setAuthRateWindowSeconds(Number(event.target.value))}
          />
        </label>
      </div>

      <div className="mt-5 flex flex-wrap items-end gap-3 rounded-[var(--ds-radius-md)] border border-dashed border-[var(--ds-color-border)] p-3">
        <label className="min-w-48 flex-1 text-xs text-[var(--ds-color-text-muted)]">
          测试收件邮箱
          <input
            className={fieldClass}
            type="email"
            value={testTo}
            onChange={(event) => setTestTo(event.target.value)}
            placeholder="you@example.com"
          />
        </label>
        <Button type="button" variant="outline" onClick={testEmail} disabled={loading !== null}>
          {loading === 'test' ? (
            <Loader2 className="size-4 animate-spin" />
          ) : (
            <Mail className="size-4" />
          )}
          发送测试邮件
        </Button>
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
          {status.text}
        </div>
      ) : null}

      <div className="mt-6 flex flex-wrap gap-2 border-t border-[var(--ds-color-border)] pt-5">
        <Button type="submit" disabled={loading !== null}>
          {loading === 'save' ? (
            <Loader2 className="size-4 animate-spin" />
          ) : (
            <Save className="size-4" />
          )}
          保存系统设置
        </Button>
        <Button type="button" variant="ghost" onClick={load} disabled={loading !== null}>
          {loading === 'load' ? (
            <Loader2 className="size-4 animate-spin" />
          ) : (
            <RefreshCw className="size-4" />
          )}
          重新读取
        </Button>
      </div>
    </form>
  );
}
