import { Badge, Button, cn } from '@dreamsite/baseline';
import {
  CheckCircle2,
  Loader2,
  Mail,
  RefreshCw,
  Trash2,
  UserPlus,
  Users,
  XCircle,
} from 'lucide-react';
import { type FormEvent, useCallback, useEffect, useState } from 'react';
import {
  fetchMembers,
  inviteMember,
  removeMember,
  type SiteInvitation,
  type SiteMember,
  updateMemberRole,
} from '../lib/api';

const fieldClass =
  'mt-1.5 w-full rounded-[var(--ds-radius-md)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg)] px-3 py-2.5 text-sm text-[var(--ds-color-text)] outline-none transition placeholder:text-[var(--ds-color-text-muted)] focus:border-[var(--ds-color-brand)]';

type Status = { tone: 'info' | 'success' | 'error'; text: string } | null;

export function MembersPanel({ siteSlug }: { siteSlug: string }) {
  const [members, setMembers] = useState<SiteMember[]>([]);
  const [invitations, setInvitations] = useState<SiteInvitation[]>([]);
  const [email, setEmail] = useState('');
  const [role, setRole] = useState('editor');
  const [status, setStatus] = useState<Status>(null);
  const [inviteUrl, setInviteUrl] = useState('');
  const [loading, setLoading] = useState<'load' | 'invite' | 'update' | 'remove' | null>(null);

  const load = useCallback(async () => {
    setLoading('load');
    setStatus(null);

    try {
      const data = await fetchMembers();
      setMembers(data.members);
      setInvitations(data.invitations);
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '读取成员失败' });
    } finally {
      setLoading(null);
    }
  }, []);

  // biome-ignore lint/correctness/useExhaustiveDependencies: reload when the site changes
  useEffect(() => {
    void load();
  }, [siteSlug]);

  async function invite(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading('invite');
    setStatus(null);
    setInviteUrl('');

    try {
      const data = await inviteMember(email, role);
      setEmail('');

      if (data.added) {
        setStatus({ tone: 'success', text: '已把现有用户加入站点。' });
      } else if (data.inviteUrl) {
        setInviteUrl(data.inviteUrl);
        setStatus({
          tone: 'success',
          text: data.emailSent ? '邀请邮件已发送。' : '开发环境未配置 SMTP，请复制下面的邀请链接。',
        });
      } else {
        setStatus({ tone: 'success', text: '邀请已创建。' });
      }

      await load();
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '邀请失败' });
    } finally {
      setLoading(null);
    }
  }

  async function changeRole(member: SiteMember, nextRole: string) {
    setLoading('update');
    setStatus(null);

    try {
      await updateMemberRole(member.userId, nextRole);
      await load();
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '修改失败' });
    } finally {
      setLoading(null);
    }
  }

  async function remove(member: SiteMember) {
    setLoading('remove');
    setStatus(null);

    try {
      await removeMember(member.userId);
      await load();
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '移除失败' });
    } finally {
      setLoading(null);
    }
  }

  return (
    <div className="ds-surface mt-6 rounded-[var(--ds-radius-lg)] p-5 sm:p-7">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p className="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-[0.24em] text-[var(--ds-color-text-muted)]">
            <Users className="size-3 text-[var(--ds-color-brand)]" />
            MEMBERS
          </p>
          <h2 className="ds-display mt-2 text-lg font-semibold text-[var(--ds-color-text)]">
            站点成员
          </h2>
          <p className="mt-1 text-[11px] leading-5 text-[var(--ds-color-text-muted)]">
            owner 可以管理全部配置；editor 可编辑身份与布局；viewer 只读。
          </p>
        </div>
        <Button type="button" variant="ghost" size="sm" onClick={load} disabled={loading !== null}>
          {loading === 'load' ? (
            <Loader2 className="size-3.5 animate-spin" />
          ) : (
            <RefreshCw className="size-3.5" />
          )}
          刷新
        </Button>
      </div>

      <div className="mt-4 space-y-2">
        {members.map((member) => (
          <div
            key={member.userId}
            className="flex flex-wrap items-center justify-between gap-3 rounded-[var(--ds-radius-md)] border border-[var(--ds-color-border)] px-3 py-2.5"
          >
            <div className="min-w-0">
              <p className="truncate text-xs font-medium text-[var(--ds-color-text)]">
                {member.displayName || member.email}
              </p>
              <p className="truncate text-[10px] text-[var(--ds-color-text-muted)]">
                {member.email}
              </p>
            </div>
            <div className="flex items-center gap-2">
              {member.role === 'owner' ? (
                <Badge variant="success">owner</Badge>
              ) : (
                <>
                  <select
                    className="h-8 rounded-[var(--ds-radius-pill)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg)] px-2 text-[10px] text-[var(--ds-color-text)]"
                    value={member.role}
                    onChange={(event) => void changeRole(member, event.target.value)}
                    disabled={loading !== null}
                  >
                    <option value="editor">editor</option>
                    <option value="viewer">viewer</option>
                  </select>
                  <button
                    type="button"
                    className="inline-flex size-8 items-center justify-center rounded-full text-[var(--ds-color-text-muted)] transition hover:text-[var(--ds-color-danger)]"
                    onClick={() => void remove(member)}
                    disabled={loading !== null}
                    aria-label={`移除 ${member.email}`}
                  >
                    <Trash2 className="size-3.5" />
                  </button>
                </>
              )}
            </div>
          </div>
        ))}
      </div>

      {invitations.length > 0 ? (
        <div className="mt-4 space-y-2">
          <p className="text-[10px] uppercase tracking-[0.18em] text-[var(--ds-color-text-muted)]">
            待接受邀请
          </p>
          {invitations.map((invitation) => (
            <div
              key={invitation.id}
              className="flex items-center justify-between gap-3 rounded-[var(--ds-radius-md)] border border-dashed border-[var(--ds-color-border)] px-3 py-2 text-[11px]"
            >
              <span className="truncate text-[var(--ds-color-text-muted)]">{invitation.email}</span>
              <Badge variant="outline">{invitation.role}</Badge>
            </div>
          ))}
        </div>
      ) : null}

      <form
        onSubmit={invite}
        className="mt-5 rounded-[var(--ds-radius-md)] border border-dashed border-[var(--ds-color-border)] p-3"
      >
        <p className="text-[11px] font-medium text-[var(--ds-color-text)]">邀请成员</p>
        <div className="mt-3 grid gap-3 sm:grid-cols-[minmax(0,1fr)_140px_auto] sm:items-end">
          <label className="block text-xs text-[var(--ds-color-text-muted)]">
            邮箱
            <input
              className={fieldClass}
              type="email"
              value={email}
              onChange={(event) => setEmail(event.target.value)}
              placeholder="friend@example.com"
              required
            />
          </label>
          <label className="block text-xs text-[var(--ds-color-text-muted)]">
            角色
            <select
              className={fieldClass}
              value={role}
              onChange={(event) => setRole(event.target.value)}
            >
              <option value="editor">editor</option>
              <option value="viewer">viewer</option>
            </select>
          </label>
          <Button type="submit" disabled={loading !== null}>
            {loading === 'invite' ? (
              <Loader2 className="size-4 animate-spin" />
            ) : (
              <UserPlus className="size-4" />
            )}
            邀请
          </Button>
        </div>
      </form>

      {inviteUrl ? (
        <p className="mt-3 break-all rounded-[var(--ds-radius-md)] bg-[var(--ds-color-bg-elevated)] p-2 text-[10px] text-[var(--ds-color-text-muted)]">
          邀请链接：
          <a className="underline" href={inviteUrl}>
            {inviteUrl}
          </a>
        </p>
      ) : null}

      {status ? (
        <div
          className={cn(
            'mt-4 flex items-start gap-2 rounded-[var(--ds-radius-md)] border px-3 py-2.5 text-[11px] leading-5',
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
            <Mail className="mt-0.5 size-3.5 shrink-0" />
          )}
          {status.text}
        </div>
      ) : null}
    </div>
  );
}
