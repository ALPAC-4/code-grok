package main

import (
	"log"

	"code-grok-backend/internal/api"
	"code-grok-backend/internal/config"
)

func main() {
	cfg := config.Load()

	router, err := api.SetupRouter(cfg)
	if err != nil {
		log.Fatalf("Failed to setup router: %v", err)
	}

	log.Printf("Starting server on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
