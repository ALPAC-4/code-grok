import { create } from 'zustand';
import type { Message } from '../api/types';

interface ChatState {
  messages: Message[];
  isLoading: boolean;
  error: string | null;
  currentCode: {
    filePath: string;
    content: string;
    language: string;
    startLine?: number;
    highlightLine?: number;
    highlightEndLine?: number;
  } | null;

  addMessage: (message: Message) => void;
  updateLastMessage: (content: string) => void;
  appendToLastMessage: (chunk: string) => void;
  setLoading: (loading: boolean) => void;
  setError: (error: string | null) => void;
  setCode: (code: ChatState['currentCode']) => void;
  clearCode: () => void;
  clearMessages: () => void;
}

export const useChatStore = create<ChatState>((set) => ({
  messages: [],
  isLoading: false,
  error: null,
  currentCode: null,

  addMessage: (message) =>
    set((state) => ({ messages: [...state.messages, message] })),

  updateLastMessage: (content) =>
    set((state) => {
      const messages = [...state.messages];
      if (messages.length > 0) {
        messages[messages.length - 1] = {
          ...messages[messages.length - 1],
          content,
        };
      }
      return { messages };
    }),

  appendToLastMessage: (chunk) =>
    set((state) => {
      const messages = [...state.messages];
      if (messages.length > 0) {
        messages[messages.length - 1] = {
          ...messages[messages.length - 1],
          content: messages[messages.length - 1].content + chunk,
        };
      }
      return { messages };
    }),

  setLoading: (isLoading) => set({ isLoading }),

  setError: (error) => set({ error }),

  setCode: (currentCode) => set({ currentCode }),

  clearCode: () => set({ currentCode: null }),

  clearMessages: () => set({ messages: [] }),
}));
