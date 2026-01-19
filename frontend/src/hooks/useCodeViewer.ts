import { useCallback } from 'react';
import { useChatStore } from '../stores/chatStore';
import { fetchCode } from '../api/client';

export function useCodeViewer() {
  const { currentCode, setCode, clearCode, setError } = useChatStore();

  const openCode = useCallback(
    async (filePath: string, line?: number, endLine?: number) => {
      try {
        const response = await fetchCode(filePath, line, endLine);
        setCode({
          filePath: response.file_path,
          content: response.content,
          language: response.language,
          startLine: response.line_start,
          highlightLine: line,
          highlightEndLine: endLine,
        });
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Failed to load code');
      }
    },
    [setCode, setError]
  );

  return {
    currentCode,
    openCode,
    clearCode,
  };
}
