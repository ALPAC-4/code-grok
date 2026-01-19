import { Prism as SyntaxHighlighter } from 'react-syntax-highlighter';
import { oneDark } from 'react-syntax-highlighter/dist/esm/styles/prism';

interface CodeBlockProps {
  code: string;
  language: string;
  highlightLine?: number;
  highlightEndLine?: number;
  startLine?: number;
}

export function CodeBlock({
  code,
  language,
  highlightLine,
  highlightEndLine,
  startLine = 1,
}: CodeBlockProps) {
  const isLineHighlighted = (lineNumber: number) => {
    if (!highlightLine) return false;
    const endLine = highlightEndLine ?? highlightLine;
    return lineNumber >= highlightLine && lineNumber <= endLine;
  };

  return (
    <SyntaxHighlighter
      language={language}
      style={oneDark}
      showLineNumbers
      startingLineNumber={startLine}
      wrapLines
      lineProps={(lineNumber) => {
        const style: React.CSSProperties = { display: 'block' };
        if (isLineHighlighted(lineNumber)) {
          style.backgroundColor = 'rgba(255, 255, 0, 0.2)';
          style.borderLeft = '3px solid #fbbf24';
          style.marginLeft = '-3px';
        }
        return { style };
      }}
      customStyle={{
        margin: 0,
        borderRadius: 0,
        fontSize: '14px',
        lineHeight: '1.5',
      }}
    >
      {code}
    </SyntaxHighlighter>
  );
}
