package rag

import (
	"context"
	"fmt"
	"strings"

	"code-grok-backend/internal/llm"
)

const systemPrompt = `You are an AI assistant that answers questions about a codebase.

Follow these rules when answering:
1. Only answer based on the provided context
2. When mentioning code locations, always include the file path and line numbers
   Example: ` + "`src/utils/helper.ts:42-58`" + `
3. If the information is not in the context, say "I couldn't find that information in the codebase"
4. Use markdown format for code blocks`

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type GenerateStreamRequest struct {
	Question string
	Context  []Document
	History  []ChatMessage
}

type Generator struct {
	client *llm.OpenAIClient
}

func NewGenerator(client *llm.OpenAIClient) *Generator {
	return &Generator{client: client}
}

func (g *Generator) GenerateStream(ctx context.Context, req GenerateStreamRequest) (<-chan string, <-chan error) {
	userPrompt := buildUserPrompt(req.Question, req.Context, req.History)

	return g.client.GenerateStream(ctx, llm.GenerateRequest{
		SystemPrompt: systemPrompt,
		UserPrompt:   userPrompt,
	})
}

func (g *Generator) Generate(ctx context.Context, question string, docs []Document) (string, error) {
	userPrompt := buildUserPrompt(question, docs, nil)

	return g.client.Generate(ctx, llm.GenerateRequest{
		SystemPrompt: systemPrompt,
		UserPrompt:   userPrompt,
	})
}

func buildUserPrompt(question string, docs []Document, history []ChatMessage) string {
	var sb strings.Builder

	// Add context from retrieved documents
	sb.WriteString("## Context\n")
	for i, doc := range docs {
		sb.WriteString(fmt.Sprintf("### Document %d\n", i+1))
		// Only include line numbers if they're set (non-zero)
		if doc.LineStart > 0 && doc.LineEnd > 0 {
			sb.WriteString(fmt.Sprintf("File: `%s:%d-%d`\n", doc.FilePath, doc.LineStart, doc.LineEnd))
		} else {
			sb.WriteString(fmt.Sprintf("File: `%s`\n", doc.FilePath))
		}
		sb.WriteString(fmt.Sprintf("Type: %s\n", doc.Type))
		sb.WriteString(fmt.Sprintf("Description:\n%s\n", doc.Content))

		// Include actual source code if available
		if doc.Code != "" {
			sb.WriteString(fmt.Sprintf("\nSource Code:\n```\n%s\n```\n", doc.Code))
		}
		sb.WriteString("\n")
	}

	// Add conversation history if present
	if len(history) > 0 {
		sb.WriteString("## Conversation History\n")
		for _, msg := range history {
			if msg.Role == "user" {
				sb.WriteString(fmt.Sprintf("User: %s\n", msg.Content))
			} else {
				sb.WriteString(fmt.Sprintf("Assistant: %s\n", msg.Content))
			}
		}
		sb.WriteString("\n")
	}

	sb.WriteString(fmt.Sprintf("## Question\n%s", question))

	return sb.String()
}
