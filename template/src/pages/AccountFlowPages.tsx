import { Button, cn, PageFrame } from '@dreamsite/baseline';
import { CheckCircle2, KeyRound, Loader2, Mail, ShieldCheck, XCircle } from 'lucide-react';
import { type FormEvent, useEffect, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { forgotPassword, resetPassword, verifyEmail } from '../lib/api';

const fieldClass =
  'mt-1.5 w-full rounded-[var(--ds-radius-md)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg)] px-3 py-2.5 text-sm text-[var(--ds-color-text)] outline-none transition placeholder:text-[var(--ds-color-text-muted)] focus:border-[var(--ds-color-brand)]';

type Status = { tone: 'info' | 'success' | 'error'; text: string } | null;

function StatusBox({ status }: { status: Status }) {
  if (!status) {
    return null;
  }

  return (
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
  );
}

export function ForgotPasswordPage() {
  const [email, setEmail] = useState('');
  const [status, setStatus] = useState<Status>(null);
  const [actionUrl, setActionUrl] = useState('');
  const [loading, setLoading] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading(true);
    setStatus(null);
    setActionUrl('');

    try {
      const data = await forgotPassword(email);
      setStatus({
        tone: 'success',
        text: data.emailSent
          ? '重置邮件已发送，请检查邮箱。'
          : '如果这个邮箱存在，我们已经生成了重置链接。',
      });

      if (data.actionUrl) {
        setActionUrl(data.actionUrl);
      }
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '发送失败' });
    } finally {
      setLoading(false);
    }
  }

  return (
    <PageFrame
      eyebrow="ACCOUNT"
      title="找回密码"
      description="输入注册邮箱，我们会发送一条 30 分钟内有效的重置链接。为防邮箱枚举，无论邮箱是否存在都会返回成功。"
    >
      <form
        onSubmit={submit}
        className="ds-surface mx-auto max-w-xl rounded-[var(--ds-radius-lg)] p-6"
      >
        <div className="flex items-center gap-2">
          <span className="flex size-9 items-center justify-center rounded-full bg-[var(--ds-color-brand)]/10 text-[var(--ds-color-brand)]">
            <Mail className="size-4" />
          </span>
          <h2 className="ds-display text-lg font-semibold text-[var(--ds-color-text)]">
            发送重置链接
          </h2>
        </div>

        <label className="mt-5 block text-xs text-[var(--ds-color-text-muted)]">
          邮箱
          <input
            className={fieldClass}
            type="email"
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            placeholder="you@example.com"
            required
          />
        </label>

        <StatusBox status={status} />

        {actionUrl ? (
          <p className="mt-3 text-[11px]">
            开发环境未配置 SMTP，可直接打开：
            <a className="ml-1 text-[var(--ds-color-brand)] underline" href={actionUrl}>
              重置链接
            </a>
          </p>
        ) : null}

        <div className="mt-6 flex flex-wrap gap-2 border-t border-[var(--ds-color-border)] pt-5">
          <Button type="submit" disabled={loading}>
            {loading ? <Loader2 className="size-4 animate-spin" /> : <Mail className="size-4" />}
            发送重置链接
          </Button>
          <Link to="/login">
            <Button type="button" variant="ghost">
              返回登录
            </Button>
          </Link>
        </div>
      </form>
    </PageFrame>
  );
}

export function ResetPasswordPage() {
  const [params] = useSearchParams();
  const token = params.get('token') ?? '';
  const [password, setPassword] = useState('');
  const [status, setStatus] = useState<Status>(null);
  const [done, setDone] = useState(false);
  const [loading, setLoading] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading(true);
    setStatus(null);

    try {
      await resetPassword(token, password);
      setDone(true);
      setStatus({ tone: 'success', text: '密码已重置，请用新密码登录。' });
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '重置失败' });
    } finally {
      setLoading(false);
    }
  }

  return (
    <PageFrame
      eyebrow="ACCOUNT"
      title="设置新密码"
      description="重置链接 30 分钟内有效，且只能使用一次。"
    >
      <form
        onSubmit={submit}
        className="ds-surface mx-auto max-w-xl rounded-[var(--ds-radius-lg)] p-6"
      >
        <div className="flex items-center gap-2">
          <span className="flex size-9 items-center justify-center rounded-full bg-[var(--ds-color-brand)]/10 text-[var(--ds-color-brand)]">
            <KeyRound className="size-4" />
          </span>
          <h2 className="ds-display text-lg font-semibold text-[var(--ds-color-text)]">新密码</h2>
        </div>

        {!token ? (
          <p className="mt-5 text-[11px] text-[var(--ds-color-danger)]">
            链接缺少 token，请重新申请。
          </p>
        ) : null}

        <label className="mt-5 block text-xs text-[var(--ds-color-text-muted)]">
          新密码
          <input
            className={fieldClass}
            type="password"
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            placeholder="至少 8 位"
            autoComplete="new-password"
            required
          />
        </label>

        <StatusBox status={status} />

        <div className="mt-6 flex flex-wrap gap-2 border-t border-[var(--ds-color-border)] pt-5">
          <Button type="submit" disabled={loading || !token || done}>
            {loading ? (
              <Loader2 className="size-4 animate-spin" />
            ) : (
              <KeyRound className="size-4" />
            )}
            保存新密码
          </Button>
          {done ? (
            <Link to="/login">
              <Button type="button" variant="outline">
                去登录
              </Button>
            </Link>
          ) : null}
        </div>
      </form>
    </PageFrame>
  );
}

export function VerifyEmailPage() {
  const [params] = useSearchParams();
  const token = params.get('token') ?? '';
  const [status, setStatus] = useState<Status>({ tone: 'info', text: '正在验证邮箱…' });
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;

    if (!token) {
      setStatus({ tone: 'error', text: '链接缺少 token，请重新发送验证邮件。' });
      setLoading(false);
      return;
    }

    void verifyEmail(token)
      .then(() => {
        if (!cancelled) {
          setStatus({ tone: 'success', text: '邮箱验证成功，可以继续管理站点。' });
        }
      })
      .catch((error: unknown) => {
        if (!cancelled) {
          setStatus({
            tone: 'error',
            text: error instanceof Error ? error.message : '验证失败',
          });
        }
      })
      .finally(() => {
        if (!cancelled) {
          setLoading(false);
        }
      });

    return () => {
      cancelled = true;
    };
  }, [token]);

  return (
    <PageFrame
      eyebrow="ACCOUNT"
      title="验证邮箱"
      description="验证后账号会更安全，也方便后续找回密码。"
    >
      <div className="ds-surface mx-auto max-w-xl rounded-[var(--ds-radius-lg)] p-6">
        <StatusBox status={status} />
        <div className="mt-5 flex flex-wrap gap-2">
          {loading ? (
            <Loader2 className="size-4 animate-spin text-[var(--ds-color-text-muted)]" />
          ) : (
            <Link to="/manage">
              <Button>进入管理</Button>
            </Link>
          )}
          <Link to="/sites">
            <Button variant="outline">我的站点</Button>
          </Link>
        </div>
      </div>
    </PageFrame>
  );
}
