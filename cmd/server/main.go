package main

import (
	"log"
	"os"

	"github.com/oniharnantyo/llmock/internal/config"
	"github.com/oniharnantyo/llmock/internal/handlers"
	"github.com/oniharnantyo/llmock/internal/providers/gemini"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Set Gin mode
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create router
	router := gin.Default()

	// Add custom logging middleware
	router.Use(handlers.LoggingMiddleware())

	// Initialize Gemini provider
	geminiProvider := gemini.NewGeminiProvider(cfg)

	// Setup routes
	handlers.SetupRoutes(router, geminiProvider)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = cfg.Server.Port
	}

	log.Printf("Starting llmock server on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
