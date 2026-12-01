import { Badge, Button, cn, type IdentityConfig, useSite } from '@dreamsite/baseline';
import { CheckCircle2, Loader2, RefreshCw, Save, UserRound, XCircle } from 'lucide-react';
import { useCallback, useEffect, useState } from 'react';

interface IdentityPanelProps {
  token: string;
}

interface IdentityResponse {
  configured: boolean;
  identity?: IdentityConfig;
}

interface Draft {
  userDisplayName: string;
  userInitials: string;
  userNote: string;
  characterName: string;
  characterInitials: string;
  characterStatus: string;
  characterTagline: string;
  statsText: string;
  greeting: string;
  suggestionsText: string;
}

type Status = { tone: 'info' | 'success' | 'error'; text: string } | null;

const fieldClass =
  'mt-1.5 w-full rounded-[var(--ds-radius-md)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg)] px-3 py-2.5 text-sm text-[var(--ds-color-text)] outline-none transition placeholder:text-[var(--ds-color-text-muted)] focus:border-[var(--ds-color-brand)]';

function toDraft(identity?: IdentityConfig): Draft {
  return {
    userDisplayName: identity?.user.displayName ?? '',
    userInitials: identity?.user.initials ?? '',
    userNote: identity?.user.note ?? '',
    characterName: identity?.character.name ?? '',
    characterInitials: identity?.character.initials ?? '',
    characterStatus: identity?.character.status ?? '在线',
    characterTagline: identity?.character.tagline ?? '',
    statsText: (identity?.character.stats ?? [])
      .map((stat) => `${stat.label}: ${stat.value}`)
      .join('\n'),
    greeting: identity?.welcome.greeting ?? '',
    suggestionsText: (identity?.welcome.suggestions ?? []).join('\n'),
  };
}

function toIdentity(draft: Draft): IdentityConfig {
  return {
    user: {
      name: 'user',
      displayName: draft.userDisplayName.trim(),
      initials: draft.userInitials.trim(),
      note: draft.userNote.trim(),
    },
    character: {
      name: draft.characterName.trim(),
      initials: draft.characterInitials.trim(),
      status: draft.characterStatus.trim() || '在线',
      tagline: draft.characterTagline.trim(),
      stats: draft.statsText
        .split('\n')
        .map((line) => line.split(/[:：]/).map((part) => part.trim()))
        .filter((parts) => parts.length >= 2 && parts[0] && parts[1])
        .map(([label, value]) => ({ label: label ?? '', value: value ?? '' }))
        .slice(0, 6),
    },
    welcome: {
      greeting: draft.greeting.trim(),
      suggestions: draft.suggestionsText
        .split(/\n|,/)
        .map((item) => item.trim())
        .filter(Boolean)
        .slice(0, 8),
    },
  };
}

async function readError(response: Response): Promise<string> {
  try {
    const data = (await response.json()) as { error?: { message?: string } };
    return data.error?.message ?? `HTTP ${response.status}`;
  } catch {
    return `HTTP ${response.status}`;
  }
}

export function IdentityPanel({ token }: IdentityPanelProps) {
  const { identity, setIdentity } = useSite();
  const [draft, setDraft] = useState<Draft>(() => toDraft(identity));
  const [status, setStatus] = useState<Status>(null);
  const [loading, setLoading] = useState<'load' | 'save' | null>(null);

  const load = useCallback(async () => {
    if (!token.trim()) {
      setStatus({ tone: 'info', text: '先填写管理令牌，再读取身份配置。' });
      return;
    }

    setLoading('load');
    setStatus(null);

    try {
      const response = await fetch('/api/v1/admin/identity', {
        headers: { 'X-Admin-Token': token },
      });

      if (!response.ok) {
        throw new Error(await readError(response));
      }

      const data = (await response.json()) as IdentityResponse;

      if (data.configured && data.identity) {
        setDraft(toDraft(data.identity));
        setIdentity(data.identity);
        setStatus({ tone: 'success', text: '已读取订单身份配置。' });
      } else {
        setStatus({ tone: 'info', text: '后端还没有保存过身份配置，当前显示 template 默认值。' });
      }
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '读取失败' });
    } finally {
      setLoading(null);
    }
  }, [setIdentity, token]);

  // biome-ignore lint/correctness/useExhaustiveDependencies: load once with the initial admin token
  useEffect(() => {
    void load();
  }, []);

  async function save() {
    const next = toIdentity(draft);

    if (!next.user.displayName || !next.character.name) {
      setStatus({ tone: 'error', text: '使用者称呼和角色名不能为空。' });
      return;
    }

    setLoading('save');
    setStatus(null);

    try {
      const response = await fetch('/api/v1/admin/identity', {
        method: 'PUT',
        headers: {
          'content-type': 'application/json',
          'X-Admin-Token': token,
        },
        body: JSON.stringify(next),
      });

      if (!response.ok) {
        throw new Error(await readError(response));
      }

      const data = (await response.json()) as IdentityResponse;

      if (data.identity) {
        setIdentity(data.identity);
        setDraft(toDraft(data.identity));
      }

      setStatus({ tone: 'success', text: '订单身份已保存，页面会立即使用新配置。' });
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '保存失败' });
    } finally {
      setLoading(null);
    }
  }

  function update<K extends keyof Draft>(key: K, value: Draft[K]) {
    setDraft((current) => ({ ...current, [key]: value }));
  }

  return (
    <div className="ds-surface mt-6 rounded-[var(--ds-radius-lg)] p-5 sm:p-7">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p className="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-[0.24em] text-[var(--ds-color-text-muted)]">
            <UserRound className="size-3 text-[var(--ds-color-brand)]" />
            ORDER IDENTITY
          </p>
          <h2 className="ds-display mt-2 text-lg font-semibold text-[var(--ds-color-text)]">
            使用者、角色与欢迎语
          </h2>
          <p className="mt-1 text-[11px] leading-5 text-[var(--ds-color-text-muted)]">
            这些是下单后由运营填写的订单内容，不由 AI 生成。保存后首页、聊天和角色卡会立即更新。
          </p>
        </div>
        <Badge variant="outline">订单级配置</Badge>
      </div>

      <div className="mt-5 grid gap-4 sm:grid-cols-2">
        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          使用者称呼
          <input
            className={fieldClass}
            value={draft.userDisplayName}
            onChange={(event) => update('userDisplayName', event.target.value)}
            placeholder="例如：兔兔"
          />
        </label>
        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          使用者简称
          <input
            className={fieldClass}
            value={draft.userInitials}
            onChange={(event) => update('userInitials', event.target.value)}
            placeholder="例如：兔"
          />
        </label>
        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          使用者备注
          <input
            className={fieldClass}
            value={draft.userNote}
            onChange={(event) => update('userNote', event.target.value)}
            placeholder="例如：面包色兔兔"
          />
        </label>
        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          角色名
          <input
            className={fieldClass}
            value={draft.characterName}
            onChange={(event) => update('characterName', event.target.value)}
            placeholder="例如：狗狗女王"
          />
        </label>
        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          角色简称
          <input
            className={fieldClass}
            value={draft.characterInitials}
            onChange={(event) => update('characterInitials', event.target.value)}
            placeholder="例如：汪"
          />
        </label>
        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          角色状态
          <input
            className={fieldClass}
            value={draft.characterStatus}
            onChange={(event) => update('characterStatus', event.target.value)}
            placeholder="例如：在狗堡等你"
          />
        </label>
      </div>

      <label className="mt-4 block text-xs text-[var(--ds-color-text-muted)]">
        角色一句话设定
        <input
          className={fieldClass}
          value={draft.characterTagline}
          onChange={(event) => update('characterTagline', event.target.value)}
          placeholder="白色毛茸茸，立耳妙脆角……"
        />
      </label>

      <div className="mt-4 grid gap-4 lg:grid-cols-2">
        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          角色小数据
          <textarea
            className={`${fieldClass} min-h-24 resize-y font-mono text-xs`}
            value={draft.statsText}
            onChange={(event) => update('statsText', event.target.value)}
            placeholder={'小狗 jiojio: 9 只\n狗堡: 恒温\n今日心情: 想被摸头'}
          />
          <span className="mt-1 block text-[10px] leading-5 text-[var(--ds-color-text-muted)]">
            每行一个「标签: 值」，最多 6 条。
          </span>
        </label>

        <label className="block text-xs text-[var(--ds-color-text-muted)]">
          欢迎语
          <textarea
            className={`${fieldClass} min-h-24 resize-y`}
            value={draft.greeting}
            onChange={(event) => update('greeting', event.target.value)}
            placeholder="兔兔，你终于来了。"
          />
        </label>
      </div>

      <label className="mt-4 block text-xs text-[var(--ds-color-text-muted)]">
        推荐话题
        <textarea
          className={`${fieldClass} min-h-20 resize-y`}
          value={draft.suggestionsText}
          onChange={(event) => update('suggestionsText', event.target.value)}
          placeholder={'女王今天想被摸头吗？\n一起玩击 jio 吧'}
        />
        <span className="mt-1 block text-[10px] leading-5 text-[var(--ds-color-text-muted)]">
          每行一个，最多 8 条。
        </span>
      </label>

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
            <UserRound className="mt-0.5 size-3.5 shrink-0" />
          )}
          {status.text}
        </div>
      ) : null}

      <div className="mt-5 flex flex-wrap gap-2 border-t border-[var(--ds-color-border)] pt-5">
        <Button type="button" onClick={save} disabled={loading !== null}>
          {loading === 'save' ? (
            <Loader2 className="size-4 animate-spin" />
          ) : (
            <Save className="size-4" />
          )}
          保存订单身份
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
    </div>
  );
}
