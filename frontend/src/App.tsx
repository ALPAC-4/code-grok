import { Header } from './components/Layout/Header';
import { SplitPane } from './components/Layout/SplitPane';
import { ChatContainer } from './components/Chat/ChatContainer';
import { CodeViewer } from './components/CodeViewer/CodeViewer';
import { useCodeViewer } from './hooks/useCodeViewer';
import { useChatStore } from './stores/chatStore';

function App() {
  const { currentCode, openCode, clearCode } = useCodeViewer();
  const clearMessages = useChatStore((state) => state.clearMessages);

  const handleCodeClick = (filePath: string, startLine?: number, endLine?: number) => {
    openCode(filePath, startLine, endLine);
  };

  const handleClear = () => {
    clearMessages();
    clearCode();
  };

  return (
    <div className="flex flex-col h-screen">
      <Header onClear={handleClear} />
      <div className="flex-1 overflow-hidden">
        <SplitPane
          left={<ChatContainer onCodeClick={handleCodeClick} />}
          right={
            <CodeViewer
              filePath={currentCode?.filePath ?? null}
              content={currentCode?.content ?? null}
              language={currentCode?.language ?? 'typescript'}
              startLine={currentCode?.startLine}
              highlightLine={currentCode?.highlightLine}
              highlightEndLine={currentCode?.highlightEndLine}
              onClose={clearCode}
            />
          }
          defaultLeftWidth={50}
          minLeftWidth={25}
          minRightWidth={25}
        />
      </div>
    </div>
  );
}

export default App;
