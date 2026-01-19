# Frontend

Code Q&A chat UI built with React, Vite, and TailwindCSS.

## Install

```bash
npm install
```

## Development

```bash
npm run dev
```

Open http://localhost:5173

## Build

```bash
npm run build
```

Output in `dist/` directory.

## Features

- **Chat Interface**: Send questions and receive streaming responses
- **Code Viewer**: Click file references in answers to view source code
- **Line Highlighting**: Specific line ranges are highlighted
- **Split Pane Layout**: Resizable chat and code viewer panels

## Project Structure

```
src/
├── api/
│   ├── client.ts      # API client (SSE streaming, code fetch)
│   └── types.ts       # TypeScript types
├── components/
│   ├── Chat/
│   │   ├── ChatContainer.tsx
│   │   ├── ChatInput.tsx
│   │   ├── MessageItem.tsx
│   │   └── MessageList.tsx
│   ├── CodeViewer/
│   │   ├── CodeBlock.tsx
│   │   └── CodeViewer.tsx
│   └── Layout/
│       ├── Header.tsx
│       └── SplitPane.tsx
├── hooks/
│   ├── useChat.ts
│   └── useCodeViewer.ts
├── stores/
│   └── chatStore.ts   # Zustand state management
└── App.tsx
```

## Configuration

The API base URL is configured in `vite.config.ts` proxy settings:

```ts
proxy: {
  '/api': {
    target: 'http://localhost:8081',
    changeOrigin: true,
  },
}
```
