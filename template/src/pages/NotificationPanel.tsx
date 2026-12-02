import { Badge, Button, cn } from '@dreamsite/baseline';
import {
  BellRing,
  CheckCircle2,
  Loader2,
  Mail,
  RefreshCw,
  Save,
  Send,
  XCircle,
} from 'lucide-react';
import { type FormEvent, useCallback, useEffect, useState } from 'react';

const API_BASE = import.meta.env.VITE_API_BASE ?? '';

interface NotificationSettings {
  site: string;
  enabled: boolean;
  lowThreshold: number;
  cooldownMinutes: number;
  hasWebhook: boolean;
  webhookLast4: string;
  webhookFormat: string;
  emailRecipients: string[];
  lastAlertAt?: string;
  updatedAt: string;
  configured: boolean;
}

interface NotificationTestResponse {
  ok: boolean;
  result: {
    sent: string[];
    skipped?: string;
    errors?: string[];
  };
  error?: string;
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

function splitRecipients(value: string): string[] {
  return value
    .split(/[\s,;]+/)
    .map((item) => item.trim())
    .filter(Boolean);
}

export function NotificationPanel({ token }: { token: string }) {
  const [enabled, setEnabled] = useState(false);
  const [lowThreshold, setLowThreshold] = useState(5);
  const [cooldownMinutes, setCooldownMinutes] = useState(60);
  const [webhookFormat, setWebhookFormat] = useState('generic');
  const [webhookUrl, setWebhookUrl] = useState('');
  const [clearWebhook, setClearWebhook] = useState(false);
  const [emailRecipients, setEmailRecipients] = useState('');
  const [current, setCurrent] = useState<NotificationSettings | null>(null);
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

  const loadSettings = useCallback(async () => {
    if (!token.trim()) {
      setStatus({ tone: 'info', text: '先填写管理令牌，再读取通知配置。' });
      return;
    }

    setLoading('load');
    setStatus(null);

    try {
      const data = (await request('/api/v1/admin/notifications')) as NotificationSettings;
      setCurrent(data);
      setEnabled(data.enabled);
      setLowThreshold(data.lowThreshold);
      setCooldownMinutes(data.cooldownMinutes);
      setWebhookFormat(data.webhookFormat || 'generic');
      setEmailRecipients((data.emailRecipients ?? []).join('\n'));
      setWebhookUrl('');
      setClearWebhook(false);
      setStatus({
        tone: 'success',
        text: data.configured ? '已读取通知配置。' : '还没有保存过通知配置。',
      });
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '读取失败' });
    } finally {
      setLoading(null);
    }
  }, [request, token]);

  // biome-ignore lint/correctness/useExhaustiveDependencies: load when the admin token changes
  useEffect(() => {
    void loadSettings();
  }, [token]);

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading('save');
    setStatus(null);

    try {
      const data = (await request('/api/v1/admin/notifications', {
        method: 'PUT',
        body: JSON.stringify({
          enabled,
          lowThreshold,
          cooldownMinutes,
          webhookUrl,
          clearWebhook,
          webhookFormat,
          emailRecipients: splitRecipients(emailRecipients),
        }),
      })) as NotificationSettings;

      setCurrent(data);
      setWebhookUrl('');
      setClearWebhook(false);
      setStatus({ tone: 'success', text: '通知配置已保存。' });
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '保存失败' });
    } finally {
      setLoading(null);
    }
  }

  async function testNotification() {
    setLoading('test');
    setStatus(null);

    try {
      const data = (await request('/api/v1/admin/notifications/test', {
        method: 'POST',
      })) as NotificationTestResponse;

      if (data.ok) {
        setStatus({
          tone: 'success',
          text: `测试通知已发送：${data.result.sent.join('、')}。`,
        });
      } else {
        setStatus({
          tone: 'error',
          text: data.error ?? data.result.errors?.join('；') ?? '测试通知发送失败',
        });
      }
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '测试失败' });
    } finally {
      setLoading(null);
    }
  }

  return (
    <form onSubmit={save} className="ds-surface mt-6 rounded-[var(--ds-radius-lg)] p-5 sm:p-7">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p className="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-[0.24em] text-[var(--ds-color-text-muted)]">
            <BellRing className="size-3 text-[var(--ds-color-brand)]" />
            NOTIFICATIONS
          </p>
          <h2 className="ds-display mt-2 text-lg font-semibold text-[var(--ds-color-text)]">
            低余额通知
          </h2>
          <p className="mt-1 text-[11px] leading-5 text-[var(--ds-color-text-muted)]">
            余量查询成功后，如果低于阈值，会按冷却时间向 Webhook / 邮箱发送提醒。
          </p>
        </div>
        <Badge variant={current?.configured && current.enabled ? 'success' : 'outline'}>
          {current?.configured ? (current.enabled ? '已启用' : '已暂停') : '未配置'}
        </Badge>
      </div>

      <div className="mt-5 grid gap-4 sm:grid-cols-2">
        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          低余额阈值
          <input
            className={fieldClass}
            type="number"
            min={0}
            step={0.5}
            value={lowThreshold}
            onChange={(event) => setLowThreshold(Number(event.target.value))}
          />
        </label>

        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          冷却时间（分钟）
          <input
            className={fieldClass}
            type="number"
            min={1}
            max={1440}
            value={cooldownMinutes}
            onChange={(event) => setCooldownMinutes(Number(event.target.value))}
          />
        </label>

        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          Webhook 格式
          <select
            className={fieldClass}
            value={webhookFormat}
            onChange={(event) => setWebhookFormat(event.target.value)}
          >
            <option value="generic">通用 JSON</option>
            <option value="wecom">企业微信机器人</option>
            <option value="dingtalk">钉钉机器人</option>
          </select>
        </label>

        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          Webhook 地址
          <input
            className={fieldClass}
            type="password"
            value={webhookUrl}
            onChange={(event) => setWebhookUrl(event.target.value)}
            placeholder={
              current?.hasWebhook
                ? `已保存（末四位 ${current.webhookLast4}），留空保持不变`
                : 'https://...'
            }
            autoComplete="new-password"
          />
        </label>
      </div>

      {current?.hasWebhook ? (
        <label className="mt-3 inline-flex items-center gap-2 text-[11px] text-[var(--ds-color-text-muted)]">
          <input
            type="checkbox"
            checked={clearWebhook}
            onChange={(event) => setClearWebhook(event.target.checked)}
            className="size-3.5 accent-[var(--ds-color-brand)]"
          />
          清除已保存的 Webhook
        </label>
      ) : null}

      <label className="mt-4 block text-xs text-[var(--ds-color-text-muted)]">
        邮件收件人
        <textarea
          className={cn(fieldClass, 'min-h-20 resize-y')}
          value={emailRecipients}
          onChange={(event) => setEmailRecipients(event.target.value)}
          placeholder="每行一个，或使用逗号分隔"
        />
        <span className="mt-1 block text-[10px] leading-5 text-[var(--ds-color-text-muted)]">
          邮件通道需要服务端配置 `DS_SMTP_HOST`、`DS_SMTP_FROM` 等环境变量。
        </span>
      </label>

      <label className="mt-4 inline-flex items-center gap-2 text-[11px] text-[var(--ds-color-text)]">
        <input
          type="checkbox"
          checked={enabled}
          onChange={(event) => setEnabled(event.target.checked)}
          className="size-3.5 accent-[var(--ds-color-brand)]"
        />
        启用低余额通知
      </label>

      {current?.lastAlertAt ? (
        <p className="mt-3 inline-flex items-center gap-1.5 text-[10px] text-[var(--ds-color-text-muted)]">
          <Mail className="size-3" />
          上次提醒：
          {new Intl.DateTimeFormat('zh-CN', {
            dateStyle: 'short',
            timeStyle: 'short',
          }).format(new Date(current.lastAlertAt))}
        </p>
      ) : null}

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
            <BellRing className="mt-0.5 size-3.5 shrink-0" />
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
          保存通知配置
        </Button>
        <Button
          type="button"
          variant="outline"
          onClick={testNotification}
          disabled={loading !== null}
        >
          {loading === 'test' ? (
            <Loader2 className="size-4 animate-spin" />
          ) : (
            <Send className="size-4" />
          )}
          发送测试通知
        </Button>
        <Button type="button" variant="ghost" onClick={loadSettings} disabled={loading !== null}>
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
