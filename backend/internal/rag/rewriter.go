package rag

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"code-grok-backend/internal/llm"
)

const rewritePrompt = `You are a search query optimizer for a code documentation system.

## Document Schema
Each code component in the documentation has these fields:
- **Location**: file path and line numbers (e.g., "backend/internal/config/config.go:17-27")
- **Purpose**: what the component does
- **Parameters**: function parameters
- **Returns**: return values
- **Key Values**: constants, default values, config values, magic numbers
- **Logic Flow**: step-by-step explanation of the algorithm/process
- **Dependencies**: imports and called functions

## Your Task
Given the conversation history and current question, generate:
1. A search-optimized query targeting the relevant fields
2. A hypothetical document snippet matching the schema above

## Field Targeting Guide
- Questions about "what is X" or "how does X work" → target Purpose, Logic Flow
- Questions about default values, constants, config → target Key Values
- Questions about function signatures → target Parameters, Returns
- Questions about imports or calls → target Dependencies
- Questions about file location → target Location

Conversation History:
%s

Current Question: %s

Respond in JSON format only. The hypothetical field must be a plain text STRING, not an object:
{"query": "optimized keywords", "hypothetical": "### FunctionName (L10-L20)\n- **Purpose**: description\n- **Key Values**: value1, value2"}`

type RewriteResult struct {
	Query        string `json:"query"`
	Hypothetical string `json:"hypothetical"`
}

type Rewriter struct {
	client *llm.OpenAIClient
}

func NewRewriter(client *llm.OpenAIClient) *Rewriter {
	return &Rewriter{client: client}
}

func (r *Rewriter) Rewrite(ctx context.Context, question string, history []ChatMessage) (*RewriteResult, error) {
	historyStr := formatHistory(history)

	prompt := fmt.Sprintf(rewritePrompt, historyStr, question)

	response, err := r.client.Generate(ctx, llm.GenerateRequest{
		SystemPrompt: "You are a helpful assistant that outputs valid JSON only.",
		UserPrompt:   prompt,
	})
	if err != nil {
		// Fallback: return original question if rewrite fails
		return &RewriteResult{
			Query:        question,
			Hypothetical: "",
		}, nil
	}

	// Parse JSON response
	var result RewriteResult

	// Clean response - remove markdown code blocks if present
	response = strings.TrimSpace(response)
	response = strings.TrimPrefix(response, "```json")
	response = strings.TrimPrefix(response, "```")
	response = strings.TrimSuffix(response, "```")
	response = strings.TrimSpace(response)

	if err := json.Unmarshal([]byte(response), &result); err != nil {
		// Fallback: return original question if parsing fails
		return &RewriteResult{
			Query:        question,
			Hypothetical: "",
		}, nil
	}

	return &result, nil
}

func formatHistory(history []ChatMessage) string {
	if len(history) == 0 {
		return "(No previous conversation)"
	}

	var sb strings.Builder
	// Only use last 5 messages for context
	start := 0
	if len(history) > 5 {
		start = len(history) - 5
	}

	for _, msg := range history[start:] {
		if msg.Role == "user" {
			sb.WriteString(fmt.Sprintf("User: %s\n", msg.Content))
		} else {
			// Truncate long assistant messages
			content := msg.Content
			if len(content) > 200 {
				content = content[:200] + "..."
			}
			sb.WriteString(fmt.Sprintf("Assistant: %s\n", content))
		}
	}
	return sb.String()
}
