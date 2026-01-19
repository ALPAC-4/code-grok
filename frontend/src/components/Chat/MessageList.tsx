import { useEffect, useRef } from 'react';
import { MessageItem } from './MessageItem';
import type { Message } from '../../api/types';

interface MessageListProps {
  messages: Message[];
  onCodeClick?: (filePath: string, startLine?: number, endLine?: number) => void;
}

export function MessageList({ messages, onCodeClick }: MessageListProps) {
  const bottomRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages]);

  if (messages.length === 0) {
    return (
      <div className="flex-1 flex items-center justify-center text-gray-500">
        <div className="text-center">
          <p className="text-lg mb-2">Code Q&A</p>
          <p className="text-sm">Ask questions about the codebase</p>
        </div>
      </div>
    );
  }

  return (
    <div className="flex-1 overflow-y-auto p-4">
      {messages.map((message) => (
        <MessageItem
          key={message.id}
          message={message}
          onCodeClick={onCodeClick}
        />
      ))}
      <div ref={bottomRef} />
    </div>
  );
}
