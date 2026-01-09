package handlers

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/oniharnantyo/llmock/internal/config"
	"github.com/oniharnantyo/llmock/internal/providers"
)

// SetupRoutes configures all routes for API
func SetupRoutes(router *gin.Engine, provider providers.Provider) {
	// Health check
	router.GET("/health", healthCheck)

	// Use wildcard to match all model-based endpoints
	modelsGroup := router.Group("/v1beta/models")
	{
		modelsGroup.POST("/*action", func(c *gin.Context) {
			handleModelRequest(c, provider)
		})
	}
}

// healthCheck returns health status
func healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status":   "healthy",
		"provider": "llmock",
		"version":  "1.0.0",
	})
}

// handleModelRequest handles model-based requests with dynamic action
func handleModelRequest(c *gin.Context, provider providers.Provider) {
	// Extract full path after /v1beta/models/
	path := c.Param("action")

	// Parse model name and action
	parts := strings.Split(path, ":")
	if len(parts) < 2 {
		handleModelNameError(c, path)
		return
	}

	modelName := strings.TrimPrefix(parts[0], "/") // Remove leading slash
	action := parts[1]

	// Get model type from config
	cfg := config.Get()
	modelType := "chat" // default to chat
	if cfg != nil && cfg.Gemini.Models != nil {
		// Check for exact match first
		if mt, ok := cfg.Gemini.Models[modelName]; ok {
			modelType = mt
		} else {
			// Check for wildcard match
			for pattern, mt := range cfg.Gemini.Models {
				if strings.HasSuffix(pattern, "*") && strings.HasPrefix(modelName, strings.TrimSuffix(pattern, "*")) {
					modelType = mt
					break
				}
			}
		}
	}

	// Handle query parameters for streaming (e.g., ?alt=sse)
	isStreaming := c.Query("alt") == "sse"

	// Route to appropriate handler based on action and model type
	switch action {
	case "generateContent":
		if isStreaming {
			c.Request.URL.Path = c.Request.URL.Path + "?alt=sse"
		}
		if modelType == "image" {
			if err := provider.HandleImageRequest(c); err != nil {
				c.Error(err)
			}
		} else {
			if err := provider.HandleChatRequest(c); err != nil {
				c.Error(err)
			}
		}
	case "streamGenerateContent":
		if modelType == "image" {
			if err := provider.HandleImageStreamRequest(c); err != nil {
				c.Error(err)
			}
		} else {
			if err := provider.HandleStreamRequest(c); err != nil {
				c.Error(err)
			}
		}
	case "predict":
		if isStreaming {
			c.Request.URL.Path = c.Request.URL.Path + "?alt=sse"
		}
		if err := provider.HandleImageRequest(c); err != nil {
			c.Error(err)
		}
	case "streamPredict":
		if err := provider.HandleImageStreamRequest(c); err != nil {
			c.Error(err)
		}
	default:
		handleModelNameError(c, modelName)
	}
}

// handleModelNameError handles invalid model name errors
func handleModelNameError(c *gin.Context, model string) {
	c.JSON(404, gin.H{
		"error": gin.H{
			"code":    404,
			"message": fmt.Sprintf("Invalid action for model '%s'", model),
			"status":  "NOT_FOUND",
		},
	})
}
