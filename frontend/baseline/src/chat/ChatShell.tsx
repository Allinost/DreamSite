import { SendHorizontal, Sparkles } from 'lucide-react';
import { type FormEvent, type KeyboardEvent, useEffect, useRef, useState } from 'react';
import { Avatar, Badge, Button, cn } from '../ui';
import type { ChatCharacter, ChatMessage, ChatShellProps } from './types';

function TypingDots() {
  return (
    <span className="inline-flex items-center gap-1 py-1" role="status" aria-label="正在输入">
      <span className="size-1.5 animate-bounce rounded-full bg-[var(--ds-color-text-muted)] [animation-delay:-0.25s]" />
      <span className="size-1.5 animate-bounce rounded-full bg-[var(--ds-color-text-muted)] [animation-delay:-0.12s]" />
      <span className="size-1.5 animate-bounce rounded-full bg-[var(--ds-color-text-muted)]" />
    </span>
  );
}

function MessageRow({
  message,
  character,
  isStreaming,
  isLast,
}: {
  message: ChatMessage;
  character: ChatCharacter;
  isStreaming: boolean;
  isLast: boolean;
}) {
  if (message.role === 'system') {
    return (
      <div className="flex justify-center py-2">
        <span className="rounded-[var(--ds-radius-pill)] bg-[var(--ds-color-bg-elevated)] px-3 py-1 text-[11px] text-[var(--ds-color-text-muted)]">
          {message.content}
        </span>
      </div>
    );
  }

  const isUser = message.role === 'user';
  const showCaret = !isUser && isStreaming && isLast;

  return (
    <div className={cn('flex items-end gap-2.5', isUser && 'flex-row-reverse')}>
      <Avatar
        initials={isUser ? '你' : character.initials}
        src={isUser ? undefined : character.avatar}
        size="sm"
        className="mb-1"
      />
      <div
        className={cn(
          'max-w-[82%] rounded-[var(--ds-radius-lg)] px-4 py-3 text-sm leading-7 shadow-sm',
          isUser
            ? 'rounded-br-md bg-[var(--ds-color-brand)] text-[var(--ds-color-text-inverse)]'
            : 'rounded-bl-md border border-[var(--ds-color-border)] bg-[var(--ds-color-bg-elevated)] text-[var(--ds-color-text)]',
        )}
      >
        <p className="whitespace-pre-wrap break-words">
          {message.content}
          {showCaret ? (
            <span className="ml-0.5 inline-block h-4 w-1 animate-pulse rounded-full bg-[var(--ds-color-brand)] align-middle" />
          ) : null}
        </p>
        {message.createdAt ? (
          <p
            className={cn(
              'mt-1 text-[10px] tracking-wide opacity-55',
              isUser ? 'text-right' : 'text-left',
            )}
          >
            {message.createdAt}
          </p>
        ) : null}
      </div>
    </div>
  );
}

export function ChatShell({
  messages,
  character,
  onSend,
  isStreaming = false,
  suggestions = [],
  placeholder = '说点什么…',
  disclaimer,
  className,
  compact = false,
  headerAction,
}: ChatShellProps) {
  const [input, setInput] = useState('');
  const listRef = useRef<HTMLDivElement>(null);
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const lastMessage = messages[messages.length - 1];
  const lastContentLength = lastMessage?.content.length ?? 0;

  useEffect(() => {
    const list = listRef.current;

    if (list) {
      list.scrollTo({
        top: list.scrollHeight,
        behavior: isStreaming || lastContentLength > 0 ? 'auto' : 'smooth',
      });
    }
  }, [isStreaming, lastContentLength]);

  function submit() {
    const text = input.trim();

    if (!text || isStreaming) {
      return;
    }

    onSend(text);
    setInput('');

    if (textareaRef.current) {
      textareaRef.current.style.height = '0px';
    }

    requestAnimationFrame(() => textareaRef.current?.focus());
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    submit();
  }

  function handleKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      submit();
    }
  }

  function handleChange(value: string, textarea: HTMLTextAreaElement) {
    setInput(value);
    textarea.style.height = '0px';
    textarea.style.height = `${Math.min(textarea.scrollHeight, 132)}px`;
  }

  return (
    <div
      className={cn(
        'ds-surface flex flex-col overflow-hidden rounded-[var(--ds-radius-lg)] shadow-[var(--ds-shadow-card)]',
        compact ? 'h-[560px]' : 'h-[680px] max-h-[78vh]',
        className,
      )}
    >
      <div className="flex items-center justify-between gap-3 border-b border-[var(--ds-color-border)] px-4 py-3 sm:px-5">
        <div className="flex min-w-0 items-center gap-3">
          <Avatar initials={character.initials} src={character.avatar} size="md" ring />
          <div className="min-w-0">
            <div className="flex items-center gap-2">
              <h3 className="ds-display truncate text-sm font-semibold text-[var(--ds-color-text)]">
                {character.name}
              </h3>
              <span className="inline-flex items-center gap-1 text-[10px] text-[var(--ds-color-success)]">
                <span className="size-1.5 animate-pulse rounded-full bg-[var(--ds-color-success)]" />
                在线
              </span>
            </div>
            <p className="truncate text-[11px] text-[var(--ds-color-text-muted)]">
              {character.status ?? '只属于你的对话'}
            </p>
          </div>
        </div>
        <div className="flex items-center gap-2">
          <Badge variant="outline" className="hidden sm:inline-flex">
            <Sparkles className="size-3" />
            AI 角色扮演
          </Badge>
          {headerAction}
        </div>
      </div>

      <div
        ref={listRef}
        className="ds-scrollbar flex-1 space-y-4 overflow-y-auto px-4 py-5 sm:px-5"
        aria-live="polite"
      >
        {messages.map((message, index) => (
          <MessageRow
            key={message.id}
            message={message}
            character={character}
            isStreaming={isStreaming}
            isLast={index === messages.length - 1}
          />
        ))}
        {isStreaming && lastMessage?.role === 'assistant' && lastMessage?.content.length === 0 ? (
          <div className="flex items-end gap-2.5">
            <Avatar
              initials={character.initials}
              src={character.avatar}
              size="sm"
              className="mb-1"
            />
            <div className="rounded-[var(--ds-radius-lg)] rounded-bl-md border border-[var(--ds-color-border)] bg-[var(--ds-color-bg-elevated)] px-4 py-3">
              <TypingDots />
            </div>
          </div>
        ) : null}

        {suggestions.length > 0 && messages.length <= 2 && !isStreaming ? (
          <div className="flex flex-wrap gap-2 pt-1">
            {suggestions.map((suggestion) => (
              <button
                key={suggestion}
                type="button"
                onClick={() => onSend(suggestion)}
                className="rounded-[var(--ds-radius-pill)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg-elevated)] px-3 py-1.5 text-left text-[11px] text-[var(--ds-color-text-muted)] transition hover:border-[var(--ds-color-brand)] hover:text-[var(--ds-color-brand)]"
              >
                {suggestion}
              </button>
            ))}
          </div>
        ) : null}
      </div>

      <form
        onSubmit={handleSubmit}
        className="border-t border-[var(--ds-color-border)] bg-[color-mix(in_srgb,var(--ds-color-bg)_55%,transparent)] px-3 py-3 sm:px-4"
      >
        <div className="flex items-end gap-2 rounded-[var(--ds-radius-lg)] border border-[var(--ds-color-border)] bg-[var(--ds-color-bg-elevated)] p-2 focus-within:border-[var(--ds-color-brand)]">
          <textarea
            ref={textareaRef}
            value={input}
            onChange={(event) => handleChange(event.target.value, event.currentTarget)}
            onKeyDown={handleKeyDown}
            rows={1}
            placeholder={placeholder}
            aria-label="输入消息"
            className="ds-scrollbar max-h-[132px] flex-1 resize-none bg-transparent px-2 py-2 text-sm leading-6 text-[var(--ds-color-text)] outline-none placeholder:text-[var(--ds-color-text-muted)]"
          />
          <Button
            type="submit"
            size="icon"
            aria-label="发送消息"
            disabled={!input.trim() || isStreaming}
            className="size-9"
          >
            <SendHorizontal className="size-4" />
          </Button>
        </div>
        {disclaimer ? (
          <p className="mt-2 px-1 text-center text-[10px] leading-4 text-[var(--ds-color-text-muted)]">
            {disclaimer}
          </p>
        ) : null}
      </form>
    </div>
  );
}
