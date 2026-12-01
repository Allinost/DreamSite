import { Badge, defineModule, LinkButton, type TypedModuleProps } from '@dreamsite/baseline';
import { ArrowUpRight, Radio, Sparkles } from 'lucide-react';
import { useMemo, useState } from 'react';
import { z } from 'zod';

const FeedItemSchema = z.object({
  id: z.string(),
  platform: z.string(),
  author: z.string(),
  title: z.string(),
  excerpt: z.string(),
  time: z.string(),
  tag: z.string(),
  unread: z.boolean().default(false),
});

const FeedConfigSchema = z.object({
  mode: z.enum(['aggregate', 'single']).default('aggregate'),
  platforms: z.array(z.string()).default(['B站', 'X', 'Pixiv', 'RSS']),
  singlePlatform: z.string().default('B站'),
  pageSize: z.number().int().min(1).max(50).default(6),
  digest: z
    .string()
    .default('今天有 3 条新动态。其中一条是深夜发的手书，配文只有一句「等你看到」。'),
  items: z.array(FeedItemSchema).default([]),
});

type FeedItem = z.output<typeof FeedItemSchema>;
type FeedConfig = z.output<typeof FeedConfigSchema>;
const defaultConfig = FeedConfigSchema.parse({});

const mockFeedItems: FeedItem[] = [
  {
    id: 'feed-1',
    platform: 'B站',
    author: '夜航船',
    title: '【手书】在星落之前',
    excerpt: '「如果明天就是世界尽头，今晚也想去天台看一次星星。」',
    time: '2 小时前',
    tag: '手书',
    unread: true,
  },
  {
    id: 'feed-2',
    platform: 'X',
    author: '@lumi_star',
    title: '新周边公开 · 星夜系列',
    excerpt: '亚克力立牌与徽章，今晚 20:00 开放预约。附一张未公开的线稿。',
    time: '5 小时前',
    tag: '周边',
    unread: true,
  },
  {
    id: 'feed-3',
    platform: 'Pixiv',
    author: '白川',
    title: '「冬夜」',
    excerpt: '围巾、路灯和没说完的话。全 3 张，含差分。',
    time: '昨天',
    tag: '插画',
    unread: true,
  },
  {
    id: 'feed-4',
    platform: 'RSS',
    author: '官方公告',
    title: '冬季活动「星の記憶」开启',
    excerpt: '活动时间 12 月 20 日 - 1 月 10 日，新增限定剧情与语音。',
    time: '昨天',
    tag: '官方',
    unread: false,
  },
  {
    id: 'feed-5',
    platform: 'B站',
    author: '夜航船',
    title: '直播回放：一起看完这场流星雨',
    excerpt: '两个小时的杂谈与读评论，结尾有一段没在预告里出现的清唱。',
    time: '2 天前',
    tag: '直播',
    unread: false,
  },
  {
    id: 'feed-6',
    platform: 'X',
    author: '@lumi_star',
    title: '生日倒计时 12 天',
    excerpt: '今年的生日企划正在筹备中，先放出倒计时头像。',
    time: '3 天前',
    tag: '生日',
    unread: false,
  },
  {
    id: 'feed-7',
    platform: 'Pixiv',
    author: '白川',
    title: '落书まとめ',
    excerpt: '最近的摸鱼合集，含一张双人构图。',
    time: '4 天前',
    tag: '合集',
    unread: false,
  },
  {
    id: 'feed-8',
    platform: 'RSS',
    author: '同人志情报',
    title: '新刊《夜航》通贩开始',
    excerpt: 'B5 / 48P / 全年龄向，附赠明信片。',
    time: '5 天前',
    tag: '同人志',
    unread: false,
  },
  {
    id: 'feed-9',
    platform: 'B站',
    author: '星屑电台',
    title: '翻唱「夜に駆ける」',
    excerpt: '低音ver，混音比上次干净了很多。',
    time: '6 天前',
    tag: '翻唱',
    unread: false,
  },
];

const platformColors: Record<string, string> = {
  B站: '#6fb7ff',
  X: '#d7dbe0',
  Pixiv: '#f07fa5',
  RSS: '#e7c27d',
};

function FeedSurface({ config, limit }: { config: FeedConfig; limit?: number }) {
  const platforms = useMemo(
    () => (config.mode === 'single' ? [config.singlePlatform] : config.platforms),
    [config.mode, config.platforms, config.singlePlatform],
  );
  const tabs = useMemo(
    () => (config.mode === 'single' ? [config.singlePlatform] : ['全部', ...platforms]),
    [config.mode, config.singlePlatform, platforms],
  );
  const [activePlatform, setActivePlatform] = useState(tabs[0] ?? '全部');
  const [readIds, setReadIds] = useState<Set<string>>(() => new Set());

  const items = useMemo(() => {
    const sourceItems = config.items.length > 0 ? config.items : mockFeedItems;
    const filtered = sourceItems.filter((item) => platforms.includes(item.platform));

    if (config.mode === 'aggregate' && activePlatform !== '全部') {
      return filtered.filter((item) => item.platform === activePlatform);
    }

    return filtered;
  }, [activePlatform, config.items, config.mode, platforms]);

  const visibleItems = items.slice(0, limit ?? config.pageSize);
  const unreadCount = items.filter((item) => item.unread && !readIds.has(item.id)).length;

  function markRead(id: string) {
    setReadIds((current) => {
      const next = new Set(current);
      next.add(id);
      return next;
    });
  }

  return (
    <div className="ds-surface overflow-hidden rounded-[var(--ds-radius-lg)] shadow-[var(--ds-shadow-card)]">
      <div className="border-b border-[var(--ds-color-border)] p-5">
        <div className="flex items-start justify-between gap-3">
          <div>
            <p className="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-[0.24em] text-[var(--ds-color-text-muted)]">
              <Radio className="size-3 text-[var(--ds-color-brand)]" />
              FEED
            </p>
            <h3 className="ds-display mt-2 text-lg font-semibold text-[var(--ds-color-text)]">
              TA 的今日动态
            </h3>
          </div>
          <Badge variant={unreadCount > 0 ? 'brand' : 'muted'}>{unreadCount} 未读</Badge>
        </div>

        {config.digest ? (
          <div className="mt-4 rounded-[var(--ds-radius-md)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg)]/40 p-3">
            <p className="inline-flex items-center gap-1.5 text-[10px] font-medium text-[var(--ds-color-brand)]">
              <Sparkles className="size-3" />
              AI 今日简报
            </p>
            <p className="mt-1.5 text-[11px] leading-5 text-[var(--ds-color-text-muted)]">
              {config.digest}
            </p>
          </div>
        ) : null}

        {config.mode === 'aggregate' ? (
          <div className="mt-4 flex flex-wrap gap-1.5">
            {tabs.map((tab) => (
              <button
                key={tab}
                type="button"
                onClick={() => setActivePlatform(tab)}
                className={
                  tab === activePlatform
                    ? 'rounded-[var(--ds-radius-pill)] bg-[var(--ds-color-brand)] px-2.5 py-1 text-[10px] font-medium text-[var(--ds-color-text-inverse)]'
                    : 'rounded-[var(--ds-radius-pill)] border border-[var(--ds-color-border)] px-2.5 py-1 text-[10px] text-[var(--ds-color-text-muted)] transition hover:border-[var(--ds-color-brand)] hover:text-[var(--ds-color-brand)]'
                }
              >
                {tab}
              </button>
            ))}
          </div>
        ) : null}
      </div>

      <div className="ds-scrollbar max-h-[520px] divide-y divide-[var(--ds-color-border)] overflow-y-auto">
        {visibleItems.length === 0 ? (
          <p className="p-6 text-center text-xs text-[var(--ds-color-text-muted)]">
            这个平台暂时没有动态。
          </p>
        ) : (
          visibleItems.map((item) => {
            const color = platformColors[item.platform] ?? 'var(--ds-color-brand)';
            const isRead = readIds.has(item.id) || !item.unread;

            return (
              <article key={item.id}>
                <button
                  type="button"
                  onClick={() => markRead(item.id)}
                  className="group block w-full p-4 text-left transition hover:bg-[var(--ds-color-bg)]/35 sm:p-5"
                >
                  <div className="flex items-center justify-between gap-2">
                    <div className="flex min-w-0 items-center gap-2">
                      <span
                        className="inline-flex shrink-0 items-center rounded-[var(--ds-radius-pill)] px-2 py-0.5 text-[10px] font-medium"
                        style={{ color, backgroundColor: `${color}18` }}
                      >
                        {item.platform}
                      </span>
                      <span className="truncate text-[10px] text-[var(--ds-color-text-muted)]">
                        {item.author}
                      </span>
                      {!isRead ? (
                        <span className="size-1.5 shrink-0 rounded-full bg-[var(--ds-color-brand)]" />
                      ) : null}
                    </div>
                    <span className="shrink-0 text-[10px] text-[var(--ds-color-text-muted)]">
                      {item.time}
                    </span>
                  </div>

                  <h4 className="mt-2 text-sm font-medium leading-6 text-[var(--ds-color-text)] transition group-hover:text-[var(--ds-color-brand)]">
                    {item.title}
                  </h4>
                  <p className="mt-1 line-clamp-2 text-[11px] leading-5 text-[var(--ds-color-text-muted)]">
                    {item.excerpt}
                  </p>

                  <div className="mt-2 flex items-center justify-between gap-2">
                    <Badge variant="outline">{item.tag}</Badge>
                    <span className="inline-flex items-center gap-1 text-[10px] text-[var(--ds-color-text-muted)] opacity-0 transition group-hover:opacity-100">
                      查看原文
                      <ArrowUpRight className="size-3" />
                    </span>
                  </div>
                </button>
              </article>
            );
          })
        )}
      </div>

      <div className="border-t border-[var(--ds-color-border)] p-3 text-center">
        <LinkButton href="/feed" variant="ghost" size="sm">
          查看全部动态
          <ArrowUpRight className="size-3.5" />
        </LinkButton>
      </div>
    </div>
  );
}

function FeedModule({ config }: TypedModuleProps<FeedConfig>) {
  return <FeedSurface config={config} />;
}

function FeedPage({ config }: TypedModuleProps<FeedConfig>) {
  return (
    <div className="mx-auto max-w-4xl">
      <FeedSurface config={config} limit={50} />
    </div>
  );
}

export const socialFeedModule = defineModule<FeedConfig>({
  manifest: {
    id: 'social-feed',
    name: '社媒动态',
    version: '0.1.0',
    apiVersion: 1,
    minBaseline: '>=0.1.0',
    category: 'content',
    description: '多平台聚合或单平台动态，支持未读、收藏、翻译与 AI 摘要。',
    icon: 'rss',
    slots: ['grid', 'aside', 'main'],
    sizes: ['sm', 'md', 'lg'],
    routes: [{ path: '/feed', label: '动态' }],
    nav: { label: '动态', order: 20, icon: 'rss' },
    capabilities: ['feed:read', 'storage:site'],
    permissions: ['data:feed'],
    configSchema: FeedConfigSchema,
    defaultConfig,
    data: {
      collections: ['sources', 'items', 'reads'],
      exportable: true,
      deleteOnUninstall: false,
    },
    aiTools: [
      {
        name: 'feed.today_digest',
        description: '读取今日动态摘要，在对话中自然提及。',
        sideEffect: false,
      },
    ],
  },
  Component: FeedModule,
  Page: FeedPage,
});

export type { FeedConfig };
export { FeedConfigSchema };
