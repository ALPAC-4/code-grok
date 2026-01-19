import type { ChatRequest, CodeResponse } from './types';

const API_BASE = '/api';

export async function* streamChat(request: ChatRequest): AsyncGenerator<string> {
  const response = await fetch(`${API_BASE}/chat`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(request),
  });

  if (!response.ok) {
    throw new Error(`HTTP error: ${response.status}`);
  }

  const reader = response.body?.getReader();
  if (!reader) {
    throw new Error('No response body');
  }

  const decoder = new TextDecoder();
  let buffer = '';

  while (true) {
    const { done, value } = await reader.read();
    if (done) break;

    buffer += decoder.decode(value, { stream: true });
    const lines = buffer.split('\n');
    buffer = lines.pop() || '';

    for (const line of lines) {
      if (line.startsWith('data: ')) {
        const data = line.slice(6);
        if (data === '[DONE]') {
          return;
        }
        try {
          const parsed = JSON.parse(data);
          if (parsed.content) {
            yield parsed.content;
          }
        } catch {
          // Not JSON, yield raw data
          yield data;
        }
      }
    }
  }
}

export async function fetchCode(
  filePath: string,
  startLine?: number,
  endLine?: number
): Promise<CodeResponse> {
  const params = new URLSearchParams({ path: filePath });
  if (startLine !== undefined) params.append('start', String(startLine));
  if (endLine !== undefined) params.append('end', String(endLine));

  const response = await fetch(`${API_BASE}/code?${params}`);
  if (!response.ok) {
    throw new Error(`HTTP error: ${response.status}`);
  }
  return response.json();
}
