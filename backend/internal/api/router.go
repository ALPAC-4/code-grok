package api

import (
	"code-grok-backend/internal/api/handler"
	"code-grok-backend/internal/api/middleware"
	"code-grok-backend/internal/config"
	"code-grok-backend/internal/llm"
	"code-grok-backend/internal/rag"

	"github.com/gin-gonic/gin"
)

func SetupRouter(cfg *config.Config) (*gin.Engine, error) {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())

	// Initialize OpenAI client
	openaiClient := llm.NewOpenAIClient(cfg.OpenAIAPIKey, cfg.OpenAIModel, cfg.EmbeddingModel)

	// Initialize rewriter for query optimization (Query Rewriting + HyDE)
	rewriter := rag.NewRewriter(openaiClient)

	// Initialize Qdrant retriever with rewriter
	retriever, err := rag.NewRetriever(cfg.QdrantURL, cfg.CollectionName, openaiClient, rewriter)
	if err != nil {
		return nil, err
	}

	// Initialize generator
	generator := rag.NewGenerator(openaiClient)

	// Initialize code reader for enriching documents with actual source code
	codeReader := rag.NewCodeReader(cfg.RepoPath)

	// Initialize RAG chain
	ragChain := rag.NewRAGChain(retriever, generator, codeReader)

	// Handlers
	healthHandler := handler.NewHealthHandler()
	chatHandler := handler.NewChatHandler(ragChain)
	codeHandler := handler.NewCodeHandler(cfg.RepoPath)

	// Routes
	r.GET("/health", healthHandler.Health)

	api := r.Group("/api")
	{
		api.POST("/chat", chatHandler.Chat)
		api.GET("/code", codeHandler.GetCode)
	}

	return r, nil
}
