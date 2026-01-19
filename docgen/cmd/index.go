package cmd

import (
	"fmt"

	"github.com/song-gyumin/code-grok/docgen/internal/embedder"
	"github.com/song-gyumin/code-grok/docgen/internal/indexer"
	"github.com/spf13/cobra"
)

var (
	docsDir        string
	qdrantHost     string
	qdrantPort     int
	collectionName string
)

var indexCmd = &cobra.Command{
	Use:   "index",
	Short: "Index generated documentation into Qdrant",
	Long: `Index the generated documentation files into Qdrant vector database.
Chunks the documents and creates embeddings using OpenAI's text-embedding-3-small model.`,
	RunE: runIndex,
}

func init() {
	indexCmd.Flags().StringVar(&docsDir, "docs", "./docs", "Directory containing generated documentation")
	indexCmd.Flags().StringVar(&qdrantHost, "qdrant-host", "localhost", "Qdrant server host")
	indexCmd.Flags().IntVar(&qdrantPort, "qdrant-port", 6334, "Qdrant server gRPC port")
	indexCmd.Flags().StringVar(&collectionName, "collection", "code_docs", "Qdrant collection name")
}

func runIndex(cmd *cobra.Command, args []string) error {
	fmt.Printf("Loading documents from: %s\n", docsDir)

	emb, err := embedder.New()
	if err != nil {
		return fmt.Errorf("failed to create embedder: %w", err)
	}

	idx, err := indexer.New(qdrantHost, qdrantPort, collectionName, emb)
	if err != nil {
		return fmt.Errorf("failed to create indexer: %w", err)
	}
	defer idx.Close()

	if err := idx.EnsureCollection(); err != nil {
		return fmt.Errorf("failed to ensure collection: %w", err)
	}

	count, err := idx.IndexDirectory(docsDir)
	if err != nil {
		return fmt.Errorf("failed to index documents: %w", err)
	}

	fmt.Printf("Successfully indexed %d chunks into collection '%s'\n", count, collectionName)
	return nil
}
