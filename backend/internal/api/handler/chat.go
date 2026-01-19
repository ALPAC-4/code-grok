package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"code-grok-backend/internal/rag"

	"github.com/gin-gonic/gin"
)

type ChatHandler struct {
	ragChain *rag.RAGChain
}

func NewChatHandler(ragChain *rag.RAGChain) *ChatHandler {
	return &ChatHandler{ragChain: ragChain}
}

type ChatRequest struct {
	Message string               `json:"message" binding:"required"`
	History []rag.ChatMessage    `json:"history"`
}

type SSEMessage struct {
	Type    string      `json:"type"`
	Content interface{} `json:"content,omitempty"`
	Sources interface{} `json:"sources,omitempty"`
}

func (h *ChatHandler) Chat(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Transfer-Encoding", "chunked")

	// Run RAG chain with streaming
	docs, chunks, errs, err := h.ragChain.RunStream(c.Request.Context(), rag.GenerateStreamRequest{
		Question: req.Message,
		History:  req.History,
	})
	if err != nil {
		sendSSE(c.Writer, SSEMessage{Type: "error", Content: err.Error()})
		return
	}

	c.Stream(func(w io.Writer) bool {
		select {
		case chunk, ok := <-chunks:
			if !ok {
				// Stream finished, send sources and done
				sendSSE(w, SSEMessage{Type: "sources", Sources: docs})
				sendSSE(w, SSEMessage{Type: "done"})
				return false
			}
			sendSSE(w, SSEMessage{Type: "chunk", Content: chunk})
			return true
		case err, ok := <-errs:
			if ok && err != nil {
				sendSSE(w, SSEMessage{Type: "error", Content: err.Error()})
			}
			return false
		}
	})
}

func sendSSE(w io.Writer, msg SSEMessage) {
	data, _ := json.Marshal(msg)
	w.Write([]byte("data: "))
	w.Write(data)
	w.Write([]byte("\n\n"))
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
}
