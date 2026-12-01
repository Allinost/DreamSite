import {
  type ChatMessage,
  ChatShell,
  createApiClient,
  defineModule,
  LinkButton,
  type SiteConfig,
  type TypedModuleProps,
} from '@dreamsite/baseline';
import { Maximize2, Sparkles } from 'lucide-react';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { z } from 'zod';

const ChatConfigSchema = z.object({
  characterName: z.string().optional(),
  characterInitials: z.string().optional(),
  status: z.string().optional(),
  greeting: z.string().optional(),
  suggestions: z.array(z.string()).default([]),
  disclaimer: z
    .string()
    .default('AI 角色扮演内容为虚构创作，请勿作为现实建议；你的对话不会被用于训练。'),
  transport: z.enum(['mock', 'http']).default('mock'),
  endpoint: z.string().default('/api/v1/chat/stream'),
});

type ChatConfig = z.output<typeof ChatConfigSchema>;
type ResolvedChatConfig = ChatConfig & {
  characterName: string;
  characterInitials: string;
  status: string;
  greeting: string;
  suggestions: string[];
};

const defaultConfig = ChatConfigSchema.parse({});

const timeFormatter = new Intl.DateTimeFormat('zh-CN', {
  hour: '2-digit',
  minute: '2-digit',
  hour12: false,
});

function nowLabel(): string {
  return timeFormatter.format(new Date());
}

function makeId(): string {
  if (typeof crypto !== 'undefined' && 'randomUUID' in crypto) {
    return crypto.randomUUID();
  }

  return `msg-${Date.now()}-${Math.random().toString(16).slice(2)}`;
}

function mockReply(input: string): string {
  if (/晚安|睡|困/.test(input)) {
    return '晚安。把手机放下吧，我替你守着今晚的梦。\n明天醒来的第一句话，记得留给我。';
  }

  if (/星星|夜空|月亮|看星/.test(input)) {
    return '今晚的云很薄，能看到猎户座。\n*他把窗推开一点，夜风带着凉意落在你们之间。*\n站过来些，这里视野最好。';
  }

  if (/想你|喜欢|爱|心动/.test(input)) {
    return '……你突然这么说，我会不知道该怎么回答。\n*他别开视线，耳尖却慢慢红了。*\n那就……再多说一点。';
  }

  if (/吃|饭|饿|咖啡/.test(input)) {
    return '记得吃饭。别又用一杯咖啡撑到深夜。\n*他把桌上的点心往你那边推了推。*\n这个给你，甜的。';
  }

  if (/累|难过|不开心|压力/.test(input)) {
    return '那就先不说话了。\n*他安静地坐在你旁边，没有追问。*\n我在这里。等你想说的时候再说。';
  }

  return '我在。\n*他放下手里的书，看向你。*\n慢慢说，今晚的时间都是你的。';
}

function useChatEngine(config: ResolvedChatConfig) {
  const [messages, setMessages] = useState<ChatMessage[]>(() => [
    {
      id: makeId(),
      role: 'assistant',
      content: config.greeting,
      createdAt: nowLabel(),
    },
  ]);
  const [isStreaming, setIsStreaming] = useState(false);
  const timerRef = useRef<number | null>(null);
  const abortRef = useRef<AbortController | null>(null);
  const cancelledRef = useRef(false);
  const engineTokenRef = useRef(0);

  useEffect(() => {
    setMessages((current) => {
      if (current.length !== 1) {
        return current;
      }

      const [first] = current;

      if (!first) {
        return current;
      }

      if (first.role !== 'assistant') {
        return current;
      }

      if (first.content === config.greeting) {
        return current;
      }

      return [{ ...first, content: config.greeting }];
    });
  }, [config.greeting]);

  useEffect(() => {
    const token = engineTokenRef.current + 1;
    engineTokenRef.current = token;
    cancelledRef.current = false;

    return () => {
      cancelledRef.current = true;

      // StrictMode runs setup → cleanup → setup. Deferring teardown by a
      // microtask lets the immediate re-mount cancel it, while a real unmount
      // still aborts the in-flight request.
      queueMicrotask(() => {
        if (engineTokenRef.current !== token) {
          return;
        }

        if (timerRef.current !== null) {
          window.clearInterval(timerRef.current);
          timerRef.current = null;
        }

        abortRef.current?.abort();
        abortRef.current = null;
      });
    };
  }, []);

  const appendToMessage = useCallback((id: string, chunk: string) => {
    setMessages((current) =>
      current.map((message) =>
        message.id === id ? { ...message, content: message.content + chunk } : message,
      ),
    );
  }, []);

  const completeMessage = useCallback((id: string) => {
    setMessages((current) =>
      current.map((message) =>
        message.id === id ? { ...message, pending: false, createdAt: nowLabel() } : message,
      ),
    );
  }, []);

  const streamMock = useCallback(
    (input: string, assistantId: string) => {
      const reply = mockReply(input);
      let cursor = 0;

      timerRef.current = window.setInterval(() => {
        if (cancelledRef.current) {
          if (timerRef.current !== null) {
            window.clearInterval(timerRef.current);
            timerRef.current = null;
          }
          return;
        }

        const step = 1 + Math.floor(Math.random() * 2);
        const chunk = reply.slice(cursor, cursor + step);
        cursor += chunk.length;
        appendToMessage(assistantId, chunk);

        if (cursor >= reply.length) {
          if (timerRef.current !== null) {
            window.clearInterval(timerRef.current);
            timerRef.current = null;
          }
          completeMessage(assistantId);
          setIsStreaming(false);
        }
      }, 20);
    },
    [appendToMessage, completeMessage],
  );

  const streamHttp = useCallback(
    async (input: string, assistantId: string, controller: AbortController) => {
      const client = createApiClient();

      try {
        for await (const event of client.streamChat(config.endpoint, {
          message: input,
          signal: controller.signal,
        })) {
          if (cancelledRef.current) {
            return;
          }

          if (event.event === 'delta') {
            try {
              const payload = JSON.parse(event.data) as { text?: string };

              if (payload.text) {
                appendToMessage(assistantId, payload.text);
              }
            } catch {
              appendToMessage(assistantId, event.data);
            }
          }

          if (event.event === 'error') {
            appendToMessage(assistantId, '\n\n（连接中断了。等一会儿再试试。）');
            break;
          }

          if (event.event === 'done') {
            break;
          }
        }
      } catch (error) {
        if (!(error instanceof DOMException && error.name === 'AbortError')) {
          appendToMessage(assistantId, '\n\n（暂时连不上。先当作我在看着你吧。）');
        }
      } finally {
        if (!cancelledRef.current) {
          completeMessage(assistantId);
          setIsStreaming(false);
        }
        abortRef.current = null;
      }
    },
    [appendToMessage, completeMessage, config.endpoint],
  );

  const send = useCallback(
    (raw: string) => {
      const text = raw.trim();

      if (!text || isStreaming) {
        return;
      }

      const userMessage: ChatMessage = {
        id: makeId(),
        role: 'user',
        content: text,
        createdAt: nowLabel(),
      };
      const assistantId = makeId();

      setMessages((current) => [
        ...current,
        userMessage,
        {
          id: assistantId,
          role: 'assistant',
          content: '',
          createdAt: nowLabel(),
          pending: true,
        },
      ]);
      setIsStreaming(true);

      if (config.transport === 'http') {
        const controller = new AbortController();
        abortRef.current = controller;
        void streamHttp(text, assistantId, controller);
      } else {
        streamMock(text, assistantId);
      }
    },
    [config.transport, isStreaming, streamHttp, streamMock],
  );

  return { messages, isStreaming, send };
}

function ChatSurface({
  config,
  site,
  compact = false,
  showFullLink = false,
}: {
  config: ChatConfig;
  site: SiteConfig;
  compact?: boolean;
  showFullLink?: boolean;
}) {
  const resolved = useMemo<ResolvedChatConfig>(() => {
    const character = site.identity?.character;
    const welcome = site.identity?.welcome;

    return {
      ...config,
      characterName: config.characterName ?? character?.name ?? '梦角',
      characterInitials:
        config.characterInitials ?? character?.initials ?? character?.name.slice(0, 1) ?? '梦',
      status: config.status ?? character?.status ?? '在线',
      greeting: config.greeting ?? welcome?.greeting ?? '你来了。',
      suggestions:
        config.suggestions.length > 0 ? config.suggestions : (welcome?.suggestions ?? []),
    };
  }, [config, site.identity]);

  const { messages, isStreaming, send } = useChatEngine(resolved);
  const character = useMemo(
    () => ({
      name: resolved.characterName,
      initials: resolved.characterInitials,
      status: resolved.status,
    }),
    [resolved.characterInitials, resolved.characterName, resolved.status],
  );

  return (
    <ChatShell
      messages={messages}
      character={character}
      onSend={send}
      isStreaming={isStreaming}
      suggestions={resolved.suggestions}
      placeholder={`对${resolved.characterName}说点什么…`}
      disclaimer={config.disclaimer}
      compact={compact}
      headerAction={
        showFullLink ? (
          <LinkButton href="/chat" variant="ghost" size="sm">
            <Maximize2 className="size-3.5" />
            全屏
          </LinkButton>
        ) : undefined
      }
    />
  );
}

function ChatModule({ config, site }: TypedModuleProps<ChatConfig>) {
  return (
    <div className="relative">
      <div className="mb-3 flex items-center justify-between gap-3 px-1">
        <p className="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-[0.24em] text-[var(--ds-color-text-muted)]">
          <Sparkles className="size-3 text-[var(--ds-color-brand)]" />
          CONVERSATION
        </p>
        <p className="text-[10px] text-[var(--ds-color-text-muted)]">
          {config.transport === 'http' ? '已连接后端' : '演示对话 · Mock'}
        </p>
      </div>
      <ChatSurface config={config} site={site} compact showFullLink />
    </div>
  );
}

function ChatPage({ config, site }: TypedModuleProps<ChatConfig>) {
  return (
    <div className="mx-auto max-w-4xl">
      <ChatSurface config={config} site={site} />
    </div>
  );
}

export const chatModule = defineModule<ChatConfig>({
  manifest: {
    id: 'chat',
    name: 'AI 角色对话',
    version: '0.1.0',
    apiVersion: 1,
    minBaseline: '>=0.1.0',
    category: 'companion',
    description: '以梦角身份流式对话，记住你们之间的称呼、关系和约定。',
    icon: 'message-circle',
    slots: ['grid', 'main', 'chat'],
    sizes: ['lg', 'full'],
    routes: [{ path: '/chat', label: '对话' }],
    nav: { label: '对话', order: 10, icon: 'message-circle' },
    capabilities: ['ai:chat', 'storage:site'],
    permissions: ['data:conversation'],
    configSchema: ChatConfigSchema,
    defaultConfig,
    data: {
      collections: ['conversations', 'messages'],
      exportable: true,
      deleteOnUninstall: false,
    },
    aiTools: [
      {
        name: 'chat.regenerate',
        description: '重新生成上一条角色回复。',
        sideEffect: false,
      },
    ],
  },
  Component: ChatModule,
  Page: ChatPage,
});

export type { ChatConfig };
export { ChatConfigSchema };
