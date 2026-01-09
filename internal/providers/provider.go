package providers

import "github.com/gin-gonic/gin"

// Provider defines the interface for LLM API providers
type Provider interface {
	// Name returns the provider name
	Name() string

	// HandleChatRequest handles non-streaming chat completion requests
	HandleChatRequest(c *gin.Context) error

	// HandleStreamRequest handles streaming chat completion requests (SSE)
	HandleStreamRequest(c *gin.Context) error

	// HandleImageRequest handles non-streaming image generation requests
	HandleImageRequest(c *gin.Context) error

	// HandleImageStreamRequest handles streaming image generation requests (SSE)
	HandleImageStreamRequest(c *gin.Context) error

	// ValidateRequest validates the incoming request
	ValidateRequest(c *gin.Context) error
}
