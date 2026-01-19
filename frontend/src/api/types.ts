export interface Message {
  id: string;
  role: 'user' | 'assistant';
  content: string;
  timestamp: number;
}

export interface ChatRequest {
  message: string;
  history?: Message[];
}

export interface CodeReference {
  filePath: string;
  line: number;
  endLine?: number;
}

export interface CodeResponse {
  file_path: string;
  content: string;
  language: string;
  line_start: number;
  line_end: number;
  total_lines: number;
}
