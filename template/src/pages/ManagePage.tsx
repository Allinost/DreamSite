import { Badge, Button, cn, PageFrame } from '@dreamsite/baseline';
import {
  CheckCircle2,
  Database,
  KeyRound,
  Loader2,
  PlugZap,
  RefreshCw,
  Save,
  ShieldCheck,
  XCircle,
} from 'lucide-react';
import { type FormEvent, useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import {
  type AuthSession,
  apiFetch,
  fetchSession,
  firstSiteSlug,
  getCurrentSite,
  sendVerification,
  setAdminToken,
  setCurrentSite,
} from '../lib/api';
import { IdentityPanel } from './IdentityPanel';
import { MembersPanel } from './MembersPanel';
import { NotificationPanel } from './NotificationPanel';
import { SystemSettingsPanel } from './SystemSettingsPanel';

const API_BASE = import.meta.env.VITE_API_BASE ?? '';
const ADMIN_TOKEN_KEY = 'dreamsite.adminToken';

interface SettingsResponse {
  site: string;
  provider: string;
  baseUrl: string;
  model: string;
  hasApiKey: boolean;
  apiKeyLast4: string;
  quotaMode: string;
  hasSystemToken: boolean;
  systemTokenLast4: string;
  newApiUserId: string;
  authType: string;
  oauthAuthorizeUrl: string;
  oauthTokenUrl: string;
  oauthClientId: string;
  hasOAuthClientSecret: boolean;
  oauthClientSecretLast4: string;
  oauthScopes: string;
  oauthRedirectUrl: string;
  oauthConnected: boolean;
  oauthAccountId: string;
  oauthExpiresAt?: string;
  configured: boolean;
  updatedAt: string;
}

interface TestResponse {
  ok: boolean;
  statusCode?: number;
  modelCount?: number;
  models?: string[];
  error?: string;
}

type Status = { tone: 'info' | 'success' | 'error'; text: string } | null;

const providers = [
  { value: 'new-api', label: 'New API（默认）' },
  { value: 'openai-compatible', label: 'OpenAI-compatible' },
  { value: 'ollama', label: 'Ollama' },
];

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

export function ManagePage() {
  const [token, setToken] = useState(() => {
    if (typeof window === 'undefined') {
      return '';
    }

    return (
      sessionStorage.getItem(ADMIN_TOKEN_KEY) ?? (import.meta.env.DEV ? 'dev-admin-token' : '')
    );
  });
  const [provider, setProvider] = useState('new-api');
  const [baseUrl, setBaseUrl] = useState('http://NewAPI:3000/v1');
  const [model, setModel] = useState('DeepSeek V4.1Flash');
  const [apiKey, setApiKey] = useState('');
  const [clearApiKey, setClearApiKey] = useState(false);
  const [quotaMode, setQuotaMode] = useState('key');
  const [newApiUserId, setNewApiUserId] = useState('');
  const [systemToken, setSystemToken] = useState('');
  const [clearSystemToken, setClearSystemToken] = useState(false);
  const [oauthAuthorizeUrl, setOauthAuthorizeUrl] = useState('');
  const [oauthTokenUrl, setOauthTokenUrl] = useState('');
  const [oauthClientId, setOauthClientId] = useState('');
  const [oauthClientSecret, setOauthClientSecret] = useState('');
  const [clearOAuthClientSecret, setClearOAuthClientSecret] = useState(false);
  const [oauthScopes, setOauthScopes] = useState('');
  const [oauthRedirectUrl, setOauthRedirectUrl] = useState('');
  const [oauthLoading, setOauthLoading] = useState(false);
  const [oauthNotice] = useState<Status>(() => {
    if (typeof window === 'undefined') {
      return null;
    }

    const params = new URLSearchParams(window.location.search);
    const oauth = params.get('oauth');

    if (oauth === 'success') {
      return { tone: 'success', text: 'OAuth 授权成功，访问令牌已加密保存。' };
    }

    if (oauth === 'error') {
      return { tone: 'error', text: params.get('message') ?? 'OAuth 授权失败' };
    }

    return null;
  });
  const [current, setCurrent] = useState<SettingsResponse | null>(null);
  const [status, setStatus] = useState<Status>(null);
  const [loading, setLoading] = useState<'load' | 'save' | 'test' | null>(null);
  const [testResult, setTestResult] = useState<TestResponse | null>(null);
  const [session, setSession] = useState<AuthSession | null>(null);
  const [sessionLoading, setSessionLoading] = useState(true);
  const [currentSiteSlug, setCurrentSiteSlug] = useState(getCurrentSite());
  const [verificationAction, setVerificationAction] = useState('');

  const request = useCallback(async (path: string, init?: RequestInit) => {
    const response = await apiFetch(`${API_BASE}${path}`, init);

    if (!response.ok) {
      throw new Error(await readError(response));
    }

    return (await response.json()) as unknown;
  }, []);

  const loadSettings = useCallback(async () => {
    if (!token.trim() && !session) {
      setStatus({ tone: 'info', text: '请先登录，或填写管理令牌。' });
      return;
    }

    setLoading('load');
    setStatus(null);

    try {
      if (token.trim()) {
        setAdminToken(token);
      }

      const data = (await request('/api/v1/admin/ai-settings')) as SettingsResponse;
      setCurrent(data);

      if (data.configured) {
        setProvider(data.provider || 'new-api');
        setBaseUrl(data.baseUrl || '');
        setModel(data.model || '');
        setQuotaMode(data.quotaMode || 'key');
        setNewApiUserId(data.newApiUserId || '');
        setOauthAuthorizeUrl(data.oauthAuthorizeUrl || '');
        setOauthTokenUrl(data.oauthTokenUrl || '');
        setOauthClientId(data.oauthClientId || '');
        setOauthScopes(data.oauthScopes || '');
        setOauthRedirectUrl(data.oauthRedirectUrl || '');
      }

      setStatus({
        tone: 'success',
        text: data.configured ? '已读取当前配置。' : '还没有保存过配置，填写后保存即可。',
      });
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '读取失败' });
    } finally {
      setLoading(null);
    }
  }, [request, session, token]);

  useEffect(() => {
    let cancelled = false;

    void fetchSession().then((data) => {
      if (cancelled) {
        return;
      }

      setSession(data);

      if (data) {
        setToken('');
        sessionStorage.removeItem('dreamsite.adminToken');

        const stored = getCurrentSite();
        const slug =
          stored && data.sites.some((site) => site.slug === stored) ? stored : firstSiteSlug(data);

        if (slug) {
          setCurrentSite(slug);
          setCurrentSiteSlug(slug);
        }
      }

      setSessionLoading(false);
    });

    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    if (!sessionLoading) {
      void loadSettings();
    }
  }, [loadSettings, sessionLoading]);

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading('save');
    setStatus(null);
    setTestResult(null);

    try {
      if (token.trim()) {
        setAdminToken(token);
      }
      const data = (await request('/api/v1/admin/ai-settings', {
        method: 'PUT',
        body: JSON.stringify({
          provider,
          baseUrl,
          model,
          apiKey,
          clearApiKey,
          quotaMode,
          newApiUserId,
          systemToken,
          clearSystemToken,
          oauthAuthorizeUrl,
          oauthTokenUrl,
          oauthClientId,
          oauthClientSecret,
          clearOAuthClientSecret,
          oauthScopes,
          oauthRedirectUrl,
        }),
      })) as SettingsResponse;

      setCurrent(data);
      setApiKey('');
      setClearApiKey(false);
      setSystemToken('');
      setClearSystemToken(false);
      setOauthClientSecret('');
      setClearOAuthClientSecret(false);
      setStatus({ tone: 'success', text: '配置已保存。下一次对话会使用新的供应商。' });
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '保存失败' });
    } finally {
      setLoading(null);
    }
  }

  async function testConnection() {
    setLoading('test');
    setStatus(null);
    setTestResult(null);

    try {
      if (token.trim()) {
        setAdminToken(token);
      }
      const data = (await request('/api/v1/admin/ai-settings/test', {
        method: 'POST',
        body: JSON.stringify({
          provider,
          baseUrl,
          model,
          apiKey,
          clearApiKey: false,
        }),
      })) as TestResponse;

      setTestResult(data);

      if (data.ok) {
        setStatus({ tone: 'success', text: `连接成功，找到 ${data.modelCount ?? 0} 个模型。` });
      } else {
        setStatus({ tone: 'error', text: data.error ?? '连接失败' });
      }
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '连接失败' });
    } finally {
      setLoading(null);
    }
  }

  async function startOAuth() {
    setOauthLoading(true);
    setStatus(null);

    try {
      if (token.trim()) {
        setAdminToken(token);
      }
      const data = (await request('/api/v1/admin/oauth/start', {
        method: 'POST',
      })) as { authorizeUrl?: string };

      if (!data.authorizeUrl) {
        throw new Error('后端没有返回授权地址');
      }

      window.location.assign(data.authorizeUrl);
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : 'OAuth 授权失败' });
      setOauthLoading(false);
    }
  }

  async function resendVerification() {
    setStatus(null);

    try {
      const data = await sendVerification();
      setVerificationAction(data.actionUrl ?? '');
      setStatus({
        tone: 'success',
        text: data.emailSent
          ? '验证邮件已发送，请检查邮箱。'
          : '验证邮件暂未发送：请先在系统设置里配置 SMTP，或使用下方开发链接。',
      });
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '发送失败' });
    }
  }

  const activeSite =
    session?.sites.find((site) => site.slug === currentSiteSlug) ?? session?.sites[0] ?? null;
  const role = activeSite?.role ?? (session ? 'viewer' : 'owner');
  const isOwner = !session || role === 'owner';
  const canEditContent = !session || role === 'owner' || role === 'editor';

  return (
    <PageFrame
      eyebrow="ADMIN"
      title="管理 AI 供应商"
      description="调整当前站点的 AI 供应商地址、模型与密钥。保存后，Go 后端会在下一次对话时使用新配置；密钥加密存储，不会回显明文。"
    >
      {oauthNotice ? (
        <div
          className={cn(
            'mb-5 flex items-start gap-2 rounded-[var(--ds-radius-md)] border px-3 py-2.5 text-[11px] leading-5',
            oauthNotice.tone === 'success' &&
              'border-[var(--ds-color-success)]/30 text-[var(--ds-color-success)]',
            oauthNotice.tone === 'error' &&
              'border-[var(--ds-color-danger)]/30 text-[var(--ds-color-danger)]',
            oauthNotice.tone === 'info' &&
              'border-[var(--ds-color-border)] text-[var(--ds-color-text-muted)]',
          )}
        >
          {oauthNotice.tone === 'success' ? (
            <CheckCircle2 className="mt-0.5 size-3.5 shrink-0" />
          ) : (
            <XCircle className="mt-0.5 size-3.5 shrink-0" />
          )}
          {oauthNotice.text}
        </div>
      ) : null}

      {session ? (
        <div className="ds-surface mb-5 flex flex-wrap items-center justify-between gap-3 rounded-[var(--ds-radius-lg)] px-4 py-3 text-[11px]">
          <span className="inline-flex items-center gap-2 text-[var(--ds-color-text-muted)]">
            <ShieldCheck className="size-3.5 text-[var(--ds-color-success)]" />
            已登录：{session.user.email}
            {activeSite ? (
              <span className="text-[var(--ds-color-text)]">
                · 当前站点：{activeSite.name}（/{activeSite.slug}）
              </span>
            ) : null}
          </span>
          <Link
            to="/sites"
            className="rounded-[var(--ds-radius-pill)] border border-[var(--ds-color-border)] px-3 py-1.5 text-[10px] text-[var(--ds-color-text)] transition hover:border-[var(--ds-color-brand)]"
          >
            切换站点 / 新建站点
          </Link>
          {!session.user.emailVerified ? (
            <div className="flex w-full flex-wrap items-center gap-2 border-t border-dashed border-[var(--ds-color-border)] pt-3 text-[10px] text-[var(--ds-color-warning)]">
              <span>邮箱尚未验证。</span>
              <button
                type="button"
                className="rounded-[var(--ds-radius-pill)] border border-[var(--ds-color-border)] px-2.5 py-1 text-[var(--ds-color-text)]"
                onClick={resendVerification}
              >
                发送验证邮件
              </button>
              {verificationAction ? (
                <a className="underline" href={verificationAction}>
                  开发环境验证链接
                </a>
              ) : null}
            </div>
          ) : null}
        </div>
      ) : null}

      <div className="grid gap-6 lg:grid-cols-[minmax(0,1.2fr)_minmax(300px,0.8fr)]">
        {isOwner ? (
          <form onSubmit={save} className="ds-surface rounded-[var(--ds-radius-lg)] p-5 sm:p-7">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <h2 className="ds-display text-lg font-semibold text-[var(--ds-color-text)]">
                供应商配置
              </h2>
              <Badge variant={current?.configured ? 'success' : 'outline'}>
                {current?.configured ? '已配置' : '未配置'}
              </Badge>
            </div>

            <div className="mt-5 space-y-4">
              {session ? (
                <div className="rounded-[var(--ds-radius-md)] border border-dashed border-[var(--ds-color-border)] px-3 py-2.5 text-[10px] leading-5 text-[var(--ds-color-text-muted)]">
                  已通过账号登录，无需填写管理令牌。
                  <Link to="/sites" className="ml-1 text-[var(--ds-color-brand)] hover:underline">
                    切换或新建站点
                  </Link>
                </div>
              ) : (
                <label className="block text-xs text-[var(--ds-color-text-muted)]">
                  管理令牌
                  <input
                    className={fieldClass}
                    type="password"
                    value={token}
                    onChange={(event) => setToken(event.target.value)}
                    placeholder="DS_ADMIN_TOKEN"
                    autoComplete="off"
                  />
                  <span className="mt-1 block text-[10px] leading-5 text-[var(--ds-color-text-muted)]">
                    开发环境默认 `dev-admin-token`；生产请在服务端设置 `DS_ADMIN_TOKEN`。
                  </span>
                </label>
              )}

              <div className="grid gap-4 sm:grid-cols-2">
                <label className="block text-xs text-[var(--ds-color-text-muted)]">
                  供应商
                  <select
                    className={fieldClass}
                    value={provider}
                    onChange={(event) => setProvider(event.target.value)}
                  >
                    {providers.map((item) => (
                      <option key={item.value} value={item.value}>
                        {item.label}
                      </option>
                    ))}
                  </select>
                </label>

                <label className="block text-xs text-[var(--ds-color-text-muted)]">
                  模型
                  <input
                    className={fieldClass}
                    value={model}
                    onChange={(event) => setModel(event.target.value)}
                    placeholder="DeepSeek V4.1Flash"
                  />
                </label>
              </div>

              <label className="block text-xs text-[var(--ds-color-text-muted)]">
                供应商地址
                <input
                  className={fieldClass}
                  value={baseUrl}
                  onChange={(event) => setBaseUrl(event.target.value)}
                  placeholder="http://NewAPI:3000/v1"
                />
                <span className="mt-1 block text-[10px] leading-5 text-[var(--ds-color-text-muted)]">
                  1panel-network 内用容器名；本地调试可用 `http://localhost:3000/v1`。
                </span>
              </label>

              <label className="block text-xs text-[var(--ds-color-text-muted)]">
                API Key
                <input
                  className={fieldClass}
                  type="password"
                  value={apiKey}
                  onChange={(event) => setApiKey(event.target.value)}
                  placeholder={
                    current?.hasApiKey
                      ? `已保存（末四位 ${current.apiKeyLast4}），留空保持不变`
                      : '输入 New API / OpenAI-compatible Key'
                  }
                  autoComplete="new-password"
                />
              </label>

              {current?.hasApiKey ? (
                <label className="inline-flex items-center gap-2 text-[11px] text-[var(--ds-color-text-muted)]">
                  <input
                    type="checkbox"
                    checked={clearApiKey}
                    onChange={(event) => setClearApiKey(event.target.checked)}
                    className="size-3.5 accent-[var(--ds-color-brand)]"
                  />
                  清除已保存的 API Key
                </label>
              ) : null}

              <div className="rounded-[var(--ds-radius-md)] border border-dashed border-[var(--ds-color-border)] p-3">
                <p className="text-[11px] font-medium text-[var(--ds-color-text)]">API 余量查询</p>
                <p className="mt-1 text-[10px] leading-5 text-[var(--ds-color-text-muted)]">
                  模型 Key 用于对话；账户总余额需要 New API 的「系统访问令牌 + 用户 ID」，不是
                  sk-... Key。
                </p>

                <div className="mt-3 grid gap-3 sm:grid-cols-2">
                  <label className="block text-xs text-[var(--ds-color-text-muted)]">
                    查询模式
                    <select
                      className={fieldClass}
                      value={quotaMode}
                      onChange={(event) => setQuotaMode(event.target.value)}
                    >
                      <option value="key">模型 Key 余量</option>
                      <option value="account">账户总余额</option>
                    </select>
                  </label>
                  <label className="block text-xs text-[var(--ds-color-text-muted)]">
                    New API 用户 ID
                    <input
                      className={fieldClass}
                      value={newApiUserId}
                      onChange={(event) => setNewApiUserId(event.target.value)}
                      placeholder="账户模式必填"
                    />
                  </label>
                </div>

                <label className="mt-3 block text-xs text-[var(--ds-color-text-muted)]">
                  系统访问令牌
                  <input
                    className={fieldClass}
                    type="password"
                    value={systemToken}
                    onChange={(event) => setSystemToken(event.target.value)}
                    placeholder={
                      current?.hasSystemToken
                        ? `已保存（末四位 ${current.systemTokenLast4}），留空保持不变`
                        : '账户模式必填，例如 nap_...'
                    }
                    autoComplete="new-password"
                  />
                </label>

                {current?.hasSystemToken ? (
                  <label className="mt-2 inline-flex items-center gap-2 text-[11px] text-[var(--ds-color-text-muted)]">
                    <input
                      type="checkbox"
                      checked={clearSystemToken}
                      onChange={(event) => setClearSystemToken(event.target.checked)}
                      className="size-3.5 accent-[var(--ds-color-brand)]"
                    />
                    清除已保存的系统访问令牌
                  </label>
                ) : null}
              </div>

              <div className="rounded-[var(--ds-radius-md)] border border-dashed border-[var(--ds-color-border)] p-3">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <p className="text-[11px] font-medium text-[var(--ds-color-text)]">
                    OAuth 账号授权
                  </p>
                  <Badge variant={current?.oauthConnected ? 'success' : 'outline'}>
                    {current?.oauthConnected ? '已连接' : '未连接'}
                  </Badge>
                </div>
                <p className="mt-1 text-[10px] leading-5 text-[var(--ds-color-text-muted)]">
                  可选。适用于提供标准 OAuth 2.0
                  授权码流程的供应商；访问令牌和刷新令牌都会加密保存，过期后自动刷新。
                </p>

                <div className="mt-3 grid gap-3 sm:grid-cols-2">
                  <label className="block text-xs text-[var(--ds-color-text-muted)]">
                    授权地址
                    <input
                      className={fieldClass}
                      value={oauthAuthorizeUrl}
                      onChange={(event) => setOauthAuthorizeUrl(event.target.value)}
                      placeholder="https://provider.example/oauth/authorize"
                    />
                  </label>
                  <label className="block text-xs text-[var(--ds-color-text-muted)]">
                    令牌地址
                    <input
                      className={fieldClass}
                      value={oauthTokenUrl}
                      onChange={(event) => setOauthTokenUrl(event.target.value)}
                      placeholder="https://provider.example/oauth/token"
                    />
                  </label>
                  <label className="block text-xs text-[var(--ds-color-text-muted)]">
                    Client ID
                    <input
                      className={fieldClass}
                      value={oauthClientId}
                      onChange={(event) => setOauthClientId(event.target.value)}
                      placeholder="OAuth Client ID"
                    />
                  </label>
                  <label className="block text-xs text-[var(--ds-color-text-muted)]">
                    Client Secret
                    <input
                      className={fieldClass}
                      type="password"
                      value={oauthClientSecret}
                      onChange={(event) => setOauthClientSecret(event.target.value)}
                      placeholder={
                        current?.hasOAuthClientSecret
                          ? `已保存（末四位 ${current.oauthClientSecretLast4}），留空保持不变`
                          : 'OAuth Client Secret'
                      }
                      autoComplete="new-password"
                    />
                  </label>
                  <label className="block text-xs text-[var(--ds-color-text-muted)]">
                    Scopes
                    <input
                      className={fieldClass}
                      value={oauthScopes}
                      onChange={(event) => setOauthScopes(event.target.value)}
                      placeholder="例如 openid profile"
                    />
                  </label>
                  <label className="block text-xs text-[var(--ds-color-text-muted)]">
                    回调地址
                    <input
                      className={fieldClass}
                      value={oauthRedirectUrl}
                      onChange={(event) => setOauthRedirectUrl(event.target.value)}
                      placeholder="http://localhost:8080/api/v1/oauth/callback"
                    />
                  </label>
                </div>

                {current?.hasOAuthClientSecret ? (
                  <label className="mt-2 inline-flex items-center gap-2 text-[11px] text-[var(--ds-color-text-muted)]">
                    <input
                      type="checkbox"
                      checked={clearOAuthClientSecret}
                      onChange={(event) => setClearOAuthClientSecret(event.target.checked)}
                      className="size-3.5 accent-[var(--ds-color-brand)]"
                    />
                    清除已保存的 Client Secret
                  </label>
                ) : null}

                <div className="mt-3 flex flex-wrap items-center gap-2">
                  <Button
                    type="button"
                    variant="outline"
                    onClick={startOAuth}
                    disabled={oauthLoading || loading !== null}
                  >
                    {oauthLoading ? (
                      <Loader2 className="size-4 animate-spin" />
                    ) : (
                      <ShieldCheck className="size-4" />
                    )}
                    开始 OAuth 授权
                  </Button>
                  <span className="text-[10px] leading-5 text-[var(--ds-color-text-muted)]">
                    先保存上面的授权配置，再点击授权。
                  </span>
                </div>

                {current?.oauthExpiresAt ? (
                  <p className="mt-2 text-[10px] text-[var(--ds-color-text-muted)]">
                    访问令牌到期：
                    {new Intl.DateTimeFormat('zh-CN', {
                      dateStyle: 'short',
                      timeStyle: 'short',
                    }).format(new Date(current.oauthExpiresAt))}
                  </p>
                ) : null}
              </div>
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
                保存配置
              </Button>
              <Button
                type="button"
                variant="outline"
                onClick={testConnection}
                disabled={loading !== null}
              >
                {loading === 'test' ? (
                  <Loader2 className="size-4 animate-spin" />
                ) : (
                  <PlugZap className="size-4" />
                )}
                测试连接
              </Button>
              <Button
                type="button"
                variant="ghost"
                onClick={loadSettings}
                disabled={loading !== null}
              >
                {loading === 'load' ? (
                  <Loader2 className="size-4 animate-spin" />
                ) : (
                  <RefreshCw className="size-4" />
                )}
                重新读取
              </Button>
            </div>
          </form>
        ) : (
          <div className="ds-surface rounded-[var(--ds-radius-lg)] p-5 sm:p-7">
            <h2 className="ds-display text-lg font-semibold text-[var(--ds-color-text)]">
              只读或受限角色
            </h2>
            <p className="mt-2 text-[11px] leading-6 text-[var(--ds-color-text-muted)]">
              当前角色是 <span className="font-mono text-[var(--ds-color-text)]">{role}</span>。 AI
              供应商、余量、通知和 OAuth 配置仅站点 owner 可编辑
              {canEditContent ? '；身份与布局仍可编辑。' : '。'}
            </p>
          </div>
        )}

        <div className="space-y-4">
          <div className="ds-surface rounded-[var(--ds-radius-lg)] p-5">
            <p className="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-[0.24em] text-[var(--ds-color-text-muted)]">
              <KeyRound className="size-3 text-[var(--ds-color-brand)]" />
              CURRENT
            </p>
            <dl className="mt-4 space-y-3 text-xs">
              <div className="flex items-center justify-between gap-3">
                <dt className="text-[var(--ds-color-text-muted)]">站点</dt>
                <dd className="font-mono text-[var(--ds-color-text)]">{current?.site ?? '-'}</dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-[var(--ds-color-text-muted)]">供应商</dt>
                <dd className="text-[var(--ds-color-text)]">{current?.provider ?? provider}</dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-[var(--ds-color-text-muted)]">模型</dt>
                <dd className="text-right text-[var(--ds-color-text)]">
                  {current?.model ?? model}
                </dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-[var(--ds-color-text-muted)]">API Key</dt>
                <dd className="text-[var(--ds-color-text)]">
                  {current?.hasApiKey ? `已保存 · ····${current.apiKeyLast4}` : '未保存'}
                </dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-[var(--ds-color-text-muted)]">更新于</dt>
                <dd className="text-right text-[var(--ds-color-text-muted)]">
                  {current?.updatedAt && !current.updatedAt.startsWith('0001-')
                    ? new Intl.DateTimeFormat('zh-CN', {
                        dateStyle: 'short',
                        timeStyle: 'short',
                      }).format(new Date(current.updatedAt))
                    : '-'}
                </dd>
              </div>
            </dl>
          </div>

          <div className="ds-surface rounded-[var(--ds-radius-lg)] p-5">
            <p className="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-[0.24em] text-[var(--ds-color-text-muted)]">
              <Database className="size-3 text-[var(--ds-color-brand)]" />
              STORAGE
            </p>
            <p className="mt-3 text-[11px] leading-6 text-[var(--ds-color-text-muted)]">
              配置写入 PostgreSQL 的 `site_ai_settings`，密钥加密后存于 `ai_bindings`。
              数据库不可用时回退到内存，仅用于本地调试。
            </p>
            <p className="mt-2 text-[11px] leading-6 text-[var(--ds-color-text-muted)]">
              一个用户可以拥有多个站点；站点引用自己的 binding，同一个 binding 也可以复用。
            </p>
          </div>

          {testResult?.models?.length ? (
            <div className="ds-surface rounded-[var(--ds-radius-lg)] p-5">
              <p className="text-[10px] uppercase tracking-[0.24em] text-[var(--ds-color-text-muted)]">
                可用模型
              </p>
              <div className="mt-3 flex flex-wrap gap-1.5">
                {testResult.models.map((item) => (
                  <button
                    key={item}
                    type="button"
                    onClick={() => setModel(item)}
                    className={
                      item === model
                        ? 'rounded-[var(--ds-radius-pill)] bg-[var(--ds-color-brand)] px-2.5 py-1 text-[10px] text-[var(--ds-color-text-inverse)]'
                        : 'rounded-[var(--ds-radius-pill)] border border-[var(--ds-color-border)] px-2.5 py-1 text-[10px] text-[var(--ds-color-text-muted)] transition hover:border-[var(--ds-color-brand)]'
                    }
                  >
                    {item}
                  </button>
                ))}
              </div>
            </div>
          ) : null}

          <div className="ds-surface rounded-[var(--ds-radius-lg)] border border-dashed border-[var(--ds-color-border)] p-5">
            <p className="inline-flex items-center gap-1.5 text-[11px] font-medium text-[var(--ds-color-text)]">
              <ShieldCheck className="size-3.5 text-[var(--ds-color-success)]" />
              密钥不会回显
            </p>
            <p className="mt-2 text-[10px] leading-5 text-[var(--ds-color-text-muted)]">
              前端只显示末四位；完整 Key 仅在后端解密后用于请求供应商。管理令牌保存在当前标签页的
              sessionStorage。
            </p>
          </div>
        </div>
      </div>

      {isOwner ? <NotificationPanel /> : null}
      {canEditContent ? <IdentityPanel /> : null}
      {isOwner ? <MembersPanel siteSlug={currentSiteSlug} /> : null}
      <SystemSettingsPanel />
    </PageFrame>
  );
}
