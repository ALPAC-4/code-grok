import { useCallback } from 'react';
import { useChatStore } from '../stores/chatStore';
import { streamChat } from '../api/client';
import type { Message } from '../api/types';

export function useChat() {
  const {
    messages,
    isLoading,
    error,
    addMessage,
    appendToLastMessage,
    setLoading,
    setError,
  } = useChatStore();

  const sendMessage = useCallback(
    async (content: string) => {
      if (!content.trim() || isLoading) return;

      const userMessage: Message = {
        id: crypto.randomUUID(),
        role: 'user',
        content: content.trim(),
        timestamp: Date.now(),
      };

      addMessage(userMessage);

      const assistantMessage: Message = {
        id: crypto.randomUUID(),
        role: 'assistant',
        content: '',
        timestamp: Date.now(),
      };

      addMessage(assistantMessage);
      setLoading(true);
      setError(null);

      try {
        const stream = streamChat({
          message: content.trim(),
          history: messages,
        });

        for await (const chunk of stream) {
          appendToLastMessage(chunk);
        }
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Failed to send message');
      } finally {
        setLoading(false);
      }
    },
    [messages, isLoading, addMessage, appendToLastMessage, setLoading, setError]
  );

  return {
    messages,
    isLoading,
    error,
    sendMessage,
  };
}
