interface HeaderProps {
  onClear?: () => void;
}

export function Header({ onClear }: HeaderProps) {
  return (
    <header className="flex items-center justify-between px-4 py-3 bg-gray-900 text-white border-b border-gray-700">
      <div className="flex items-center gap-3">
        <svg
          className="w-6 h-6 text-blue-400"
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeWidth={2}
            d="M10 20l4-16m4 4l4 4-4 4M6 16l-4-4 4-4"
          />
        </svg>
        <h1 className="text-lg font-semibold">Code Q&A</h1>
      </div>
      {onClear && (
        <button
          onClick={onClear}
          className="px-3 py-1 text-sm text-gray-300 hover:text-white hover:bg-gray-800 rounded transition-colors"
        >
          Clear Chat
        </button>
      )}
    </header>
  );
}
