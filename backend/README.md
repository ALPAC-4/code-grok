# Backend

RAG-based code Q&A API server built with Go and Gin.

## Build

```bash
go build -o server ./cmd/server
```

## Run

```bash
export OPENAI_API_KEY=your-key
export OPENAI_MODEL=gpt-4o-mini
export QDRANT_URL=http://localhost:6333
export REPO_PATH=/path/to/repo

./server
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `OPENAI_API_KEY` | OpenAI API key | required |
| `OPENAI_MODEL` | LLM model | `gpt-4o-mini` |
| `EMBEDDING_MODEL` | Embedding model | `text-embedding-3-small` |
| `QDRANT_URL` | Qdrant server URL | `http://localhost:6333` |
| `REPO_PATH` | Repository path for code reading | `/repo` |
| `PORT` | Server port | `8080` |
| `COLLECTION_NAME` | Qdrant collection name | `code_docs` |

## API Endpoints

### POST /api/chat
Chat with the codebase using RAG.

**Request:**
```json
{
  "message": "What does the main function do?",
  "history": []
}
```

**Response:** SSE stream
```
data: {"type":"chunk","content":"The main function..."}
data: {"type":"sources","sources":[...]}
data: {"type":"done"}
```

### GET /api/code
Fetch source code with line range.

**Query Parameters:**
- `path`: File path (required)
- `start`: Start line (default: 1)
- `end`: End line (default: 0 = entire file)
- `context`: Context lines (default: 5)

**Response:**
```json
{
  "file_path": "backend/main.go",
  "content": "package main...",
  "language": "go",
  "line_start": 1,
  "line_end": 50,
  "total_lines": 50
}
```

### GET /health
Health check endpoint.

## Architecture

```
Request → Router → Handler → RAGChain
                              ├── Rewriter (Query Rewriting + HyDE)
                              ├── Retriever (Qdrant search)
                              ├── CodeReader (Source code enrichment)
                              └── Generator (LLM response)
```
