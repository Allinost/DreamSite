import { LinkButton } from '../ui/LinkButton';
import { PageFrame } from './PageFrame';

export function NotFoundPage() {
  return (
    <PageFrame
      eyebrow="404"
      title="这一页还没有被写进故事里。"
      description="可能是链接过期了，也可能这个模块还没有启用。回到首页，继续你们的今天。"
    >
      <div className="ds-surface rounded-[var(--ds-radius-lg)] p-8 text-center">
        <p className="ds-hand text-5xl text-[var(--ds-color-brand)]">404</p>
        <p className="mt-3 text-sm text-[var(--ds-color-text-muted)]">
          页面不存在，或者尚未对访客开放。
        </p>
        <LinkButton href="/" className="mt-6">
          回到首页
        </LinkButton>
      </div>
    </PageFrame>
  );
}
