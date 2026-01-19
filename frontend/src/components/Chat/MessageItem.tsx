import type { ReactNode } from 'react';
import ReactMarkdown from 'react-markdown';
import { Prism as SyntaxHighlighter } from 'react-syntax-highlighter';
import { oneDark } from 'react-syntax-highlighter/dist/esm/styles/prism';
import type { Message } from '../../api/types';

interface MessageItemProps {
  message: Message;
  onCodeClick?: (filePath: string, startLine?: number, endLine?: number) => void;
}

// Parse file references like "src/utils.ts", "src/utils.ts:42", or "src/utils.ts:42-58"
const CODE_REF_PATTERN = /([a-zA-Z0-9_\-/.]+\.[a-zA-Z]+)(?::(\d+)(?:-(\d+))?)?/g;

export function MessageItem({ message, onCodeClick }: MessageItemProps) {
  const isUser = message.role === 'user';

  const renderContentWithCodeRefs = (text: string) => {
    const parts: (string | ReactNode)[] = [];
    let lastIndex = 0;
    let match;

    const regex = new RegExp(CODE_REF_PATTERN);
    while ((match = regex.exec(text)) !== null) {
      if (match.index > lastIndex) {
        parts.push(text.slice(lastIndex, match.index));
      }

      const filePath = match[1];
      const startLine = match[2] ? parseInt(match[2], 10) : undefined;
      const endLine = match[3] ? parseInt(match[3], 10) : undefined;
      parts.push(
        <button
          key={`${match.index}-${filePath}-${startLine}`}
          onClick={() => onCodeClick?.(filePath, startLine, endLine)}
          className="text-blue-600 hover:text-blue-800 hover:bg-blue-50 underline font-mono text-sm cursor-pointer px-1 rounded"
        >
          {match[0]}
        </button>
      );

      lastIndex = match.index + match[0].length;
    }

    if (lastIndex < text.length) {
      parts.push(text.slice(lastIndex));
    }

    return parts.length > 0 ? parts : text;
  };

  return (
    <div
      className={`flex ${isUser ? 'justify-end' : 'justify-start'} mb-4`}
    >
      <div
        className={`max-w-[80%] rounded-lg px-4 py-2 ${
          isUser
            ? 'bg-blue-600 text-white'
            : 'bg-gray-100 text-gray-900'
        }`}
      >
        {isUser ? (
          <p className="whitespace-pre-wrap">{message.content}</p>
        ) : (
          <div className="prose prose-sm max-w-none">
            <ReactMarkdown
              components={{
                code({ className, children, ...props }) {
                  const match = /language-(\w+)/.exec(className || '');
                  const inline = !match;
                  if (inline) {
                    const text = String(children);
                    // Check if this is a file reference
                    if (CODE_REF_PATTERN.test(text)) {
                      CODE_REF_PATTERN.lastIndex = 0; // Reset regex
                      return <>{renderContentWithCodeRefs(text)}</>;
                    }
                    return (
                      <code className="bg-gray-200 px-1 rounded text-sm" {...props}>
                        {children}
                      </code>
                    );
                  }
                  return (
                    <SyntaxHighlighter
                      style={oneDark}
                      language={match[1]}
                      PreTag="div"
                    >
                      {String(children).replace(/\n$/, '')}
                    </SyntaxHighlighter>
                  );
                },
                p({ children }) {
                  if (typeof children === 'string') {
                    return <p>{renderContentWithCodeRefs(children)}</p>;
                  }
                  return <p>{children}</p>;
                },
              }}
            >
              {message.content}
            </ReactMarkdown>
          </div>
        )}
      </div>
    </div>
  );
}
