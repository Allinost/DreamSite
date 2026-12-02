import { Badge, Button, PageFrame } from '@dreamsite/baseline';
import { CheckCircle2, Loader2, Mail, ShieldCheck, XCircle } from 'lucide-react';
import { useEffect, useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { acceptInvitation, fetchInvitation, type SiteInvitation, setCurrentSite } from '../lib/api';

type Status = { tone: 'info' | 'success' | 'error'; text: string } | null;

export function InvitePage() {
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const token = params.get('token') ?? '';
  const [invitation, setInvitation] = useState<SiteInvitation | null>(null);
  const [authenticated, setAuthenticated] = useState(false);
  const [userEmail, setUserEmail] = useState('');
  const [canAccept, setCanAccept] = useState(false);
  const [status, setStatus] = useState<Status>({ tone: 'info', text: '正在读取邀请…' });
  const [loading, setLoading] = useState(true);
  const [accepting, setAccepting] = useState(false);

  useEffect(() => {
    let cancelled = false;

    if (!token) {
      setStatus({ tone: 'error', text: '邀请链接缺少 token。' });
      setLoading(false);
      return;
    }

    void fetchInvitation(token)
      .then((data) => {
        if (cancelled) {
          return;
        }

        setInvitation(data.invitation);
        setAuthenticated(data.authenticated);
        setUserEmail(data.userEmail);
        setCanAccept(data.canAccept);
        setStatus(null);
      })
      .catch((error: unknown) => {
        if (!cancelled) {
          setStatus({
            tone: 'error',
            text: error instanceof Error ? error.message : '读取邀请失败',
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

  async function accept() {
    setAccepting(true);
    setStatus(null);

    try {
      const data = await acceptInvitation(token);
      setCurrentSite(data.site);
      setStatus({ tone: 'success', text: '已加入站点，正在进入管理。' });
      navigate('/manage', { replace: true });
    } catch (error) {
      setStatus({ tone: 'error', text: error instanceof Error ? error.message : '接受邀请失败' });
      setAccepting(false);
    }
  }

  const next = encodeURIComponent(`/invite?token=${token}`);

  return (
    <PageFrame
      eyebrow="INVITATION"
      title="加入 DreamSite 站点"
      description="接受邀请后，你会以指定角色加入站点。owner 管理全部配置，editor 可编辑内容，viewer 只读。"
    >
      <div className="ds-surface mx-auto max-w-xl rounded-[var(--ds-radius-lg)] p-6">
        {loading ? (
          <div className="flex items-center gap-2 text-sm text-[var(--ds-color-text-muted)]">
            <Loader2 className="size-4 animate-spin" />
            正在读取邀请…
          </div>
        ) : invitation ? (
          <>
            <div className="flex items-start gap-3">
              <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-[var(--ds-color-brand)]/10 text-[var(--ds-color-brand)]">
                <Mail className="size-4" />
              </span>
              <div>
                <h2 className="ds-display text-lg font-semibold text-[var(--ds-color-text)]">
                  {invitation.siteName}
                </h2>
                <p className="mt-1 font-mono text-[10px] text-[var(--ds-color-text-muted)]">
                  /{invitation.siteSlug}
                </p>
              </div>
            </div>

            <dl className="mt-5 space-y-2 text-[11px]">
              <div className="flex justify-between gap-3">
                <dt className="text-[var(--ds-color-text-muted)]">邀请邮箱</dt>
                <dd className="text-[var(--ds-color-text)]">{invitation.email}</dd>
              </div>
              <div className="flex justify-between gap-3">
                <dt className="text-[var(--ds-color-text-muted)]">角色</dt>
                <dd>
                  <Badge variant="outline">{invitation.role}</Badge>
                </dd>
              </div>
              <div className="flex justify-between gap-3">
                <dt className="text-[var(--ds-color-text-muted)]">当前登录</dt>
                <dd className="text-[var(--ds-color-text)]">
                  {authenticated ? userEmail : '未登录'}
                </dd>
              </div>
            </dl>

            {status ? (
              <div className="mt-4 flex items-start gap-2 text-[11px] text-[var(--ds-color-danger)]">
                <XCircle className="mt-0.5 size-3.5 shrink-0" />
                {status.text}
              </div>
            ) : null}

            <div className="mt-6 flex flex-wrap gap-2 border-t border-[var(--ds-color-border)] pt-5">
              {canAccept ? (
                <Button onClick={accept} disabled={accepting}>
                  {accepting ? (
                    <Loader2 className="size-4 animate-spin" />
                  ) : (
                    <CheckCircle2 className="size-4" />
                  )}
                  接受邀请
                </Button>
              ) : !authenticated ? (
                <>
                  <Link to={`/login?next=${next}`}>
                    <Button>登录后接受</Button>
                  </Link>
                  <Link to={`/register?next=${next}`}>
                    <Button variant="outline">使用邀请邮箱注册</Button>
                  </Link>
                </>
              ) : (
                <>
                  <p className="w-full text-[11px] text-[var(--ds-color-danger)]">
                    当前登录邮箱与邀请邮箱不一致，请退出后使用 {invitation.email} 登录。
                  </p>
                  <Link to={`/login?next=${next}`}>
                    <Button variant="outline">切换账号</Button>
                  </Link>
                </>
              )}
            </div>
          </>
        ) : (
          <div className="flex items-start gap-2 text-[11px] text-[var(--ds-color-danger)]">
            <ShieldCheck className="mt-0.5 size-3.5 shrink-0" />
            {status?.text ?? '邀请不可用'}
          </div>
        )}
      </div>
    </PageFrame>
  );
}
