package config

import (
	"os"
)

type Config struct {
	Port           string
	QdrantURL      string
	OpenAIAPIKey   string
	OpenAIModel    string
	EmbeddingModel string
	RepoPath       string
	CollectionName string
}

func Load() *Config {
	return &Config{
		Port:           getEnv("PORT", "8080"),
		QdrantURL:      getEnv("QDRANT_URL", "http://localhost:6333"),
		OpenAIAPIKey:   getEnv("OPENAI_API_KEY", ""),
		OpenAIModel:    getEnv("OPENAI_MODEL", "gpt-4o-mini"),
		EmbeddingModel: getEnv("EMBEDDING_MODEL", "text-embedding-3-small"),
		RepoPath:       getEnv("REPO_PATH", "/repo"),
		CollectionName: getEnv("COLLECTION_NAME", "code_docs"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
