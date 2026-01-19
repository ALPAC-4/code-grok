import { MessageList } from './MessageList';
import { ChatInput } from './ChatInput';
import { useChat } from '../../hooks/useChat';

interface ChatContainerProps {
  onCodeClick?: (filePath: string, startLine?: number, endLine?: number) => void;
}

export function ChatContainer({ onCodeClick }: ChatContainerProps) {
  const { messages, isLoading, error, sendMessage } = useChat();

  return (
    <div className="flex flex-col h-full bg-white">
      <MessageList messages={messages} onCodeClick={onCodeClick} />
      {error && (
        <div className="px-4 py-2 bg-red-100 text-red-700 text-sm">
          {error}
        </div>
      )}
      <ChatInput onSend={sendMessage} disabled={isLoading} />
    </div>
  );
}
