package rag

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"code-grok-backend/internal/llm"
)

type Document struct {
	Content   string  `json:"content"`
	FilePath  string  `json:"file_path"`
	LineStart int     `json:"line_start"`
	LineEnd   int     `json:"line_end"`
	Type      string  `json:"type"`
	Score     float32 `json:"score"`
	Code      string  `json:"code,omitempty"`
}

type Retriever struct {
	baseURL    string
	httpClient *http.Client
	embedder   *llm.OpenAIClient
	collection string
	rewriter   *Rewriter
}

func NewRetriever(qdrantURL, collection string, embedder *llm.OpenAIClient, rewriter *Rewriter) (*Retriever, error) {
	return &Retriever{
		baseURL:    qdrantURL,
		httpClient: &http.Client{},
		embedder:   embedder,
		collection: collection,
		rewriter:   rewriter,
	}, nil
}

type qdrantSearchRequest struct {
	Vector         []float32 `json:"vector"`
	Limit          int       `json:"limit"`
	WithPayload    bool      `json:"with_payload"`
	ScoreThreshold float32   `json:"score_threshold"`
}

type qdrantSearchResponse struct {
	Result []qdrantScoredPoint `json:"result"`
	Status string              `json:"status"`
}

type qdrantScoredPoint struct {
	ID      interface{}            `json:"id"`
	Score   float32                `json:"score"`
	Payload map[string]interface{} `json:"payload"`
}

func (r *Retriever) Search(ctx context.Context, query string, limit int, history []ChatMessage) ([]Document, error) {
	// 1. Rewrite query using LLM (Query Rewriting + HyDE)
	rewriteResult, err := r.rewriter.Rewrite(ctx, query, history)
	if err != nil {
		// Fallback to original query
		rewriteResult = &RewriteResult{Query: query}
	}

	// 2. Search with rewritten query
	docs1, err := r.searchByVector(ctx, rewriteResult.Query, limit)
	if err != nil {
		return nil, err
	}

	// 3. If hypothetical exists, search with it too
	var docs2 []Document
	if rewriteResult.Hypothetical != "" {
		docs2, _ = r.searchByVector(ctx, rewriteResult.Hypothetical, limit)
	}

	// 4. Merge and deduplicate results
	merged := mergeDocuments(docs1, docs2, limit)
	return merged, nil
}

func (r *Retriever) searchByVector(ctx context.Context, text string, limit int) ([]Document, error) {
	embedding, err := r.embedder.CreateEmbedding(ctx, text)
	if err != nil {
		return nil, err
	}

	searchReq := qdrantSearchRequest{
		Vector:         embedding,
		Limit:          limit,
		WithPayload:    true,
		ScoreThreshold: 0.2,
	}

	reqBody, err := json.Marshal(searchReq)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/collections/%s/points/search", r.baseURL, r.collection)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("qdrant search failed with status: %d", resp.StatusCode)
	}

	var searchResp qdrantSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return nil, err
	}

	return mapToDocuments(searchResp.Result), nil
}

func mergeDocuments(docs1, docs2 []Document, limit int) []Document {
	seen := make(map[string]bool)
	var merged []Document

	// Add docs from first search (higher priority)
	for _, doc := range docs1 {
		key := fmt.Sprintf("%s:%d", doc.FilePath, doc.LineStart)
		if !seen[key] {
			seen[key] = true
			merged = append(merged, doc)
		}
	}

	// Add docs from second search
	for _, doc := range docs2 {
		key := fmt.Sprintf("%s:%d", doc.FilePath, doc.LineStart)
		if !seen[key] {
			seen[key] = true
			merged = append(merged, doc)
		}
	}

	// Limit results
	if len(merged) > limit {
		merged = merged[:limit]
	}

	return merged
}

func mapToDocuments(results []qdrantScoredPoint) []Document {
	docs := make([]Document, 0, len(results))
	for _, r := range results {
		doc := Document{
			Score: r.Score,
		}

		if payload := r.Payload; payload != nil {
			if v, ok := payload["content"].(string); ok {
				doc.Content = v
			}
			if v, ok := payload["file_path"].(string); ok {
				doc.FilePath = v
			}
			if v, ok := payload["line_start"].(float64); ok {
				doc.LineStart = int(v)
			}
			if v, ok := payload["line_end"].(float64); ok {
				doc.LineEnd = int(v)
			}
			if v, ok := payload["type"].(string); ok {
				doc.Type = v
			}
		}

		docs = append(docs, doc)
	}
	return docs
}
