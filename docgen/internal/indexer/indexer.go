package indexer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/qdrant/go-client/qdrant"
	"github.com/song-gyumin/code-grok/docgen/internal/embedder"
)

// Indexer handles indexing documents into Qdrant
type Indexer struct {
	client         *qdrant.Client
	collectionName string
	embedder       *embedder.Embedder
}

// New creates a new Indexer
func New(host string, port int, collectionName string, emb *embedder.Embedder) (*Indexer, error) {
	client, err := qdrant.NewClient(&qdrant.Config{
		Host: host,
		Port: port,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Qdrant client: %w", err)
	}

	return &Indexer{
		client:         client,
		collectionName: collectionName,
		embedder:       emb,
	}, nil
}

// Close closes the Qdrant client connection
func (idx *Indexer) Close() error {
	return idx.client.Close()
}

// EnsureCollection creates the collection if it doesn't exist
func (idx *Indexer) EnsureCollection() error {
	ctx := context.Background()

	exists, err := idx.client.CollectionExists(ctx, idx.collectionName)
	if err != nil {
		return fmt.Errorf("failed to check collection existence: %w", err)
	}

	if exists {
		fmt.Printf("Collection '%s' already exists\n", idx.collectionName)
		return nil
	}

	err = idx.client.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: idx.collectionName,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     uint64(idx.embedder.EmbeddingDimension()),
			Distance: qdrant.Distance_Cosine,
		}),
	})
	if err != nil {
		return fmt.Errorf("failed to create collection: %w", err)
	}

	fmt.Printf("Created collection '%s'\n", idx.collectionName)
	return nil
}

// IndexDirectory indexes all markdown files in the given directory
func (idx *Indexer) IndexDirectory(docsDir string) (int, error) {
	ctx := context.Background()

	files, err := filepath.Glob(filepath.Join(docsDir, "*.md"))
	if err != nil {
		return 0, fmt.Errorf("failed to list files: %w", err)
	}

	if len(files) == 0 {
		return 0, fmt.Errorf("no markdown files found in %s", docsDir)
	}

	fmt.Printf("Found %d documentation files\n", len(files))

	totalChunks := 0
	for _, file := range files {
		count, err := idx.indexFile(ctx, file)
		if err != nil {
			return totalChunks, fmt.Errorf("failed to index %s: %w", file, err)
		}
		totalChunks += count
	}

	return totalChunks, nil
}

func (idx *Indexer) indexFile(ctx context.Context, filePath string) (int, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return 0, fmt.Errorf("failed to read file: %w", err)
	}

	filename := filepath.Base(filePath)
	chunks := ChunkDocument(string(content), filename)

	if len(chunks) == 0 {
		return 0, nil
	}

	fmt.Printf("  Indexing %s (%d chunks)...\n", filename, len(chunks))

	// Create embeddings in batches
	const batchSize = 20
	for i := 0; i < len(chunks); i += batchSize {
		end := i + batchSize
		if end > len(chunks) {
			end = len(chunks)
		}

		batch := chunks[i:end]
		texts := make([]string, len(batch))
		for j, chunk := range batch {
			texts[j] = chunk.Content
		}

		embeddings, err := idx.embedder.EmbedBatch(ctx, texts)
		if err != nil {
			return 0, fmt.Errorf("failed to create embeddings: %w", err)
		}

		points := make([]*qdrant.PointStruct, len(batch))
		for j, chunk := range batch {
			pointID := uuid.New().String()
			points[j] = &qdrant.PointStruct{
				Id:      qdrant.NewIDUUID(pointID),
				Vectors: qdrant.NewVectors(embeddings[j]...),
				Payload: qdrant.NewValueMap(map[string]any{
					"content":    chunk.Content,
					"file_path":  chunk.FilePath,
					"section":    chunk.Section,
					"index":      int64(chunk.Index),
					"line_start": int64(chunk.LineStart),
					"line_end":   int64(chunk.LineEnd),
				}),
			}
		}

		_, err = idx.client.Upsert(ctx, &qdrant.UpsertPoints{
			CollectionName: idx.collectionName,
			Points:         points,
		})
		if err != nil {
			return 0, fmt.Errorf("failed to upsert points: %w", err)
		}
	}

	return len(chunks), nil
}

// Search searches for similar documents
func (idx *Indexer) Search(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	embedding, err := idx.embedder.Embed(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to create query embedding: %w", err)
	}

	results, err := idx.client.Query(ctx, &qdrant.QueryPoints{
		CollectionName: idx.collectionName,
		Query:          qdrant.NewQuery(embedding...),
		Limit:          qdrant.PtrOf(uint64(limit)),
		WithPayload:    qdrant.NewWithPayload(true),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to search: %w", err)
	}

	searchResults := make([]SearchResult, len(results))
	for i, point := range results {
		searchResults[i] = SearchResult{
			Score:    point.Score,
			Content:  getStringPayload(point.Payload, "content"),
			FilePath: getStringPayload(point.Payload, "file_path"),
			Section:  getStringPayload(point.Payload, "section"),
		}
	}

	return searchResults, nil
}

// SearchResult represents a search result
type SearchResult struct {
	Score    float32
	Content  string
	FilePath string
	Section  string
}

func getStringPayload(payload map[string]*qdrant.Value, key string) string {
	if v, ok := payload[key]; ok {
		return strings.TrimSpace(v.GetStringValue())
	}
	return ""
}
