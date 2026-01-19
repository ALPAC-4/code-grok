import { CodeBlock } from './CodeBlock';

interface CodeViewerProps {
  filePath: string | null;
  content: string | null;
  language: string;
  startLine?: number;
  highlightLine?: number;
  highlightEndLine?: number;
  onClose?: () => void;
}

export function CodeViewer({
  filePath,
  content,
  language,
  startLine = 1,
  highlightLine,
  highlightEndLine,
  onClose,
}: CodeViewerProps) {
  if (!filePath || !content) {
    return (
      <div className="flex items-center justify-center h-full bg-gray-900 text-gray-400">
        <div className="text-center">
          <svg
            className="w-16 h-16 mx-auto mb-4 opacity-50"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              strokeLinecap="round"
              strokeLinejoin="round"
              strokeWidth={1.5}
              d="M10 20l4-16m4 4l4 4-4 4M6 16l-4-4 4-4"
            />
          </svg>
          <p>Click on a file reference in the chat to view code</p>
        </div>
      </div>
    );
  }

  return (
    <div className="flex flex-col h-full bg-gray-900">
      <div className="flex items-center justify-between px-4 py-2 bg-gray-800 text-gray-200 border-b border-gray-700">
        <div className="flex items-center gap-2 overflow-hidden">
          <svg
            className="w-4 h-4 flex-shrink-0"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              strokeLinecap="round"
              strokeLinejoin="round"
              strokeWidth={2}
              d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"
            />
          </svg>
          <span className="font-mono text-sm truncate" title={filePath}>
            {filePath}
          </span>
          {highlightLine && (
            <span className="text-xs text-gray-400">
              :line {highlightLine}{highlightEndLine && highlightEndLine !== highlightLine ? `-${highlightEndLine}` : ''}
            </span>
          )}
        </div>
        {onClose && (
          <button
            onClick={onClose}
            className="p-1 hover:bg-gray-700 rounded transition-colors"
            title="Close"
          >
            <svg
              className="w-4 h-4"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth={2}
                d="M6 18L18 6M6 6l12 12"
              />
            </svg>
          </button>
        )}
      </div>
      <div className="flex-1 overflow-auto">
        <CodeBlock
          code={content}
          language={language}
          startLine={startLine}
          highlightLine={highlightLine}
          highlightEndLine={highlightEndLine}
        />
      </div>
    </div>
  );
}
