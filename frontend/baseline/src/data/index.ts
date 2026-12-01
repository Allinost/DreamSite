export interface SseEvent {
  event: string;
  data: string;
  id?: string;
}

export interface SseParseOptions {
  signal?: AbortSignal;
}

export async function* parseSseStream(
  stream: ReadableStream<Uint8Array>,
  options: SseParseOptions = {},
): AsyncGenerator<SseEvent> {
  const reader = stream.getReader();
  const decoder = new TextDecoder();
  let buffer = '';

  try {
    while (true) {
      if (options.signal?.aborted) {
        throw new DOMException('SSE stream aborted', 'AbortError');
      }

      const { done, value } = await reader.read();

      if (done) {
        break;
      }

      buffer += decoder.decode(value, { stream: true });
      buffer = buffer.replace(/\r/g, '');

      let boundary = buffer.indexOf('\n\n');

      while (boundary !== -1) {
        const block = buffer.slice(0, boundary);
        buffer = buffer.slice(boundary + 2);
        const event = parseBlock(block);

        if (event) {
          yield event;
        }

        boundary = buffer.indexOf('\n\n');
      }
    }

    buffer += decoder.decode();
    buffer = buffer.replace(/\r/g, '');

    const tail = parseBlock(buffer);

    if (tail) {
      yield tail;
    }
  } finally {
    reader.releaseLock();
  }
}

function parseBlock(block: string): SseEvent | null {
  const data: string[] = [];
  let event = 'message';
  let id: string | undefined;

  for (const line of block.split('\n')) {
    if (!line || line.startsWith(':')) {
      continue;
    }

    const separator = line.indexOf(':');
    const field = separator === -1 ? line : line.slice(0, separator);
    const rawValue = separator === -1 ? '' : line.slice(separator + 1);
    const value = rawValue.startsWith(' ') ? rawValue.slice(1) : rawValue;

    if (field === 'data') {
      data.push(value);
    } else if (field === 'event') {
      event = value;
    } else if (field === 'id') {
      id = value;
    }
  }

  if (data.length === 0) {
    return null;
  }

  return { event, data: data.join('\n'), id };
}

export interface ChatStreamRequest {
  message: string;
  conversationId?: string;
  characterId?: string;
  signal?: AbortSignal;
}

export interface ApiClientOptions {
  baseUrl?: string;
  fetchImpl?: typeof fetch;
}

export function createApiClient({ baseUrl = '', fetchImpl = fetch }: ApiClientOptions = {}) {
  async function request<T>(path: string, init?: RequestInit): Promise<T> {
    const response = await fetchImpl(`${baseUrl}${path}`, {
      ...init,
      headers: {
        'content-type': 'application/json',
        ...init?.headers,
      },
    });

    if (!response.ok) {
      throw new Error(`API request failed: ${response.status} ${response.statusText}`);
    }

    return (await response.json()) as T;
  }

  async function* streamChat(path: string, body: ChatStreamRequest): AsyncGenerator<SseEvent> {
    const response = await fetchImpl(`${baseUrl}${path}`, {
      method: 'POST',
      headers: { 'content-type': 'application/json', accept: 'text/event-stream' },
      body: JSON.stringify({
        message: body.message,
        conversationId: body.conversationId,
        characterId: body.characterId,
      }),
      signal: body.signal,
    });

    if (!response.ok) {
      throw new Error(`Chat stream failed: ${response.status} ${response.statusText}`);
    }

    if (!response.body) {
      throw new Error('Chat stream is not readable in this browser.');
    }

    yield* parseSseStream(response.body, { signal: body.signal });
  }

  return { request, streamChat };
}
