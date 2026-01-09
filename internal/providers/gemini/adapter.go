package gemini

import (
	"bytes"
	"fmt"
	"io"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/oniharnantyo/llmock/internal/config"
	"github.com/oniharnantyo/llmock/internal/providers"
	"github.com/oniharnantyo/llmock/internal/responses"
)

// Provider implements the providers.Provider interface for Gemini
type Provider struct {
	cfg       *config.Config
	generator *responses.Generator
}

// NewGeminiProvider creates a new Gemini provider
func NewGeminiProvider(cfg *config.Config) providers.Provider {
	return &Provider{
		cfg:       cfg,
		generator: responses.NewGenerator(cfg),
	}
}

// Name returns provider name
func (p *Provider) Name() string {
	return "gemini"
}

// HandleChatRequest handles non-streaming chat completion requests
func (p *Provider) HandleChatRequest(c *gin.Context) error {
	// Parse request
	var req GenerateContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, ErrorResponse{
			Error: ErrorDetail{
				Code:    400,
				Message: "Invalid request body",
				Status:  "INVALID_ARGUMENT",
			},
		})
		return fmt.Errorf("invalid request body: %w", err)
	}

	// Check for error injection
	if p.generator.ShouldReturnError() {
		c.JSON(500, ErrorResponse{
			Error: ErrorDetail{
				Code:    500,
				Message: "Simulated internal error",
				Status:  "INTERNAL",
			},
		})
		return nil
	}

	// Generate response
	prompt := p.extractPrompt(req)
	responseText := p.generator.GenerateText(prompt)

	// Build response
	response := GenerateContentResponse{
		Candidates: []Candidate{
			{
				Content: Content{
					Role:  "model",
					Parts: []ContentPart{{Text: responseText}},
				},
				FinishReason: "STOP",
				Index:        0,
				SafetyRatings: []SafetyRating{
					{Category: "HARM_CATEGORY_HARASSMENT", Probability: "NEGLIGIBLE"},
					{Category: "HARM_CATEGORY_HATE_SPEECH", Probability: "NEGLIGIBLE"},
					{Category: "HARM_CATEGORY_SEXUALLY_EXPLICIT", Probability: "NEGLIGIBLE"},
					{Category: "HARM_CATEGORY_DANGEROUS_CONTENT", Probability: "NEGLIGIBLE"},
				},
			},
		},
		UsageMetadata: &UsageMetadata{
			PromptTokenCount:     len(prompt) / 4,
			CandidatesTokenCount: len(responseText) / 4,
			TotalTokenCount:      (len(prompt) + len(responseText)) / 4,
		},
	}

	c.JSON(200, response)
	return nil
}

// HandleStreamRequest handles streaming chat completion requests (SSE)
func (p *Provider) HandleStreamRequest(c *gin.Context) error {
	// Parse request
	var req GenerateContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, ErrorResponse{
			Error: ErrorDetail{
				Code:    400,
				Message: "Invalid request body",
				Status:  "INVALID_ARGUMENT",
			},
		})
		return fmt.Errorf("invalid request body: %w", err)
	}

	// Set SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	// Extract prompt
	prompt := p.extractPrompt(req)

	// Simulate TTFT delay
	time.Sleep(p.generator.GetTTFT())

	// Stream response
	ch := p.generator.GenerateStream(prompt)

	for chunk := range ch {
		// Check if client disconnected by checking context
		select {
		case <-c.Request.Context().Done():
			// Client disconnected
			return nil
		default:
		}

		streamChunk := StreamChunk{
			Candidates: []Candidate{
				{
					Content: Content{
						Role:  "model",
						Parts: []ContentPart{{Text: chunk}},
					},
					Index: 0,
				},
			},
		}

		// Write SSE chunk and check for errors
		c.SSEvent("data", streamChunk)
		c.Writer.Flush()
	}

	// Check if client is still connected before sending final chunks
	select {
	case <-c.Request.Context().Done():
		return nil
	default:
		// Send final chunk with finishReason
		finalChunk := StreamChunk{
			Candidates: []Candidate{
				{
					Content: Content{
						Role:  "model",
						Parts: []ContentPart{},
					},
					Index:        0,
					FinishReason: "STOP",
				},
			},
		}
		c.SSEvent("data", finalChunk)
		c.SSEvent("data", "[DONE]")
		c.Writer.Flush()
	}

	return nil
}

// HandleImageRequest handles non-streaming image generation requests
func (p *Provider) HandleImageRequest(c *gin.Context) error {
	// Read request body once
	bodyBytes, err := c.GetRawData()
	if err != nil {
		c.JSON(400, ErrorResponse{
			Error: ErrorDetail{
				Code:    400,
				Message: "Failed to read request body",
				Status:  "INVALID_ARGUMENT",
			},
		})
		return fmt.Errorf("failed to read request body: %w", err)
	}

	// Try to parse as ImageGenerationRequest first (legacy format)
	var imgReq ImageGenerationRequest
	if err := c.ShouldBindJSON(&imgReq); err == nil && len(imgReq.Instances) > 0 {
		// Legacy image format with instances - send legacy response
		prompt := imgReq.Instances[0].Prompt
		return p.sendImageResponseLegacy(c, prompt)
	}

	// Restore body for next attempt
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	// Try to parse as GenerateContentRequest (unified format)
	var genReq GenerateContentRequest
	if err := c.ShouldBindJSON(&genReq); err != nil {
		c.JSON(400, ErrorResponse{
			Error: ErrorDetail{
				Code:    400,
				Message: "Invalid request body",
				Status:  "INVALID_ARGUMENT",
			},
		})
		return fmt.Errorf("invalid request body: %w", err)
	}

	// Extract prompt from contents - send unified format response
	prompt := p.extractPrompt(genReq)
	return p.sendImageResponseUnified(c, prompt)
}

// sendImageResponseLegacy sends a legacy image generation response
func (p *Provider) sendImageResponseLegacy(c *gin.Context, prompt string) error {
	imageData := p.generator.GenerateImage(prompt)

	// Build response
	response := ImageGenerationResponse{
		Predictions: []ImagePrediction{
			{
				BytesBase64Encoded: imageData,
				MimeType:           "image/png",
				SafetyAttributes: []SafetyAttribute{
					{
						Name:        "safety_rating",
						Score:       0.01,
						Description: "Safe",
					},
				},
			},
		},
	}

	c.JSON(200, response)
	return nil
}

// sendImageResponseUnified sends a unified format image response (GenerateContent style)
func (p *Provider) sendImageResponseUnified(c *gin.Context, prompt string) error {
	imageData := p.generator.GenerateImage(prompt)

	// Build response in GenerateContent format with inline_data
	response := GenerateContentResponse{
		Candidates: []Candidate{
			{
				Content: Content{
					Role: "model",
					Parts: []ContentPart{
						{
							InlineData: &InlineData{
								MimeType: "image/png",
								Data:     imageData,
							},
						},
					},
				},
				FinishReason: "STOP",
				Index:        0,
				SafetyRatings: []SafetyRating{
					{Category: "HARM_CATEGORY_HARASSMENT", Probability: "NEGLIGIBLE"},
					{Category: "HARM_CATEGORY_HATE_SPEECH", Probability: "NEGLIGIBLE"},
					{Category: "HARM_CATEGORY_SEXUALLY_EXPLICIT", Probability: "NEGLIGIBLE"},
					{Category: "HARM_CATEGORY_DANGEROUS_CONTENT", Probability: "NEGLIGIBLE"},
				},
			},
		},
		UsageMetadata: &UsageMetadata{
			PromptTokenCount:     len(prompt) / 4,
			CandidatesTokenCount: len(imageData) / 4,
			TotalTokenCount:      (len(prompt) + len(imageData)) / 4,
		},
	}

	c.JSON(200, response)
	return nil
}

// HandleImageStreamRequest handles streaming image generation requests (SSE)
func (p *Provider) HandleImageStreamRequest(c *gin.Context) error {
	// Read request body once
	bodyBytes, err := c.GetRawData()
	if err != nil {
		c.JSON(400, ErrorResponse{
			Error: ErrorDetail{
				Code:    400,
				Message: "Failed to read request body",
				Status:  "INVALID_ARGUMENT",
			},
		})
		return fmt.Errorf("failed to read request body: %w", err)
	}

	// Try to parse as ImageGenerationRequest first (legacy format)
	var imgReq ImageGenerationRequest
	if err := c.ShouldBindJSON(&imgReq); err == nil && len(imgReq.Instances) > 0 {
		// Legacy image format with instances - send legacy response
		prompt := imgReq.Instances[0].Prompt
		return p.streamImageResponseLegacy(c, prompt)
	}

	// Restore body for next attempt
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	// Try to parse as GenerateContentRequest (unified format)
	var genReq GenerateContentRequest
	if err := c.ShouldBindJSON(&genReq); err != nil {
		c.JSON(400, ErrorResponse{
			Error: ErrorDetail{
				Code:    400,
				Message: "Invalid request body",
				Status:  "INVALID_ARGUMENT",
			},
		})
		return fmt.Errorf("invalid request body: %w", err)
	}

	// Extract prompt from contents - send unified format response
	prompt := p.extractPrompt(genReq)
	return p.streamImageResponseUnified(c, prompt)
}

// streamImageResponseLegacy streams a legacy format image response
func (p *Provider) streamImageResponseLegacy(c *gin.Context, prompt string) error {
	// Set SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	// Check if client is still connected before generating image
	select {
	case <-c.Request.Context().Done():
		return nil
	default:
	}

	imageData := p.generator.GenerateImage(prompt)

	// Check if client is still connected before streaming
	select {
	case <-c.Request.Context().Done():
		return nil
	default:
	}

	// Stream image as single chunk in legacy format
	prediction := ImagePrediction{
		BytesBase64Encoded: imageData,
		MimeType:           "image/png",
		SafetyAttributes: []SafetyAttribute{
			{
				Name:        "safety_rating",
				Score:       0.01,
				Description: "Safe",
			},
		},
	}

	response := ImageGenerationResponse{Predictions: []ImagePrediction{prediction}}
	c.SSEvent("data", response)
	c.SSEvent("data", "[DONE]")
	c.Writer.Flush()

	return nil
}

// streamImageResponseUnified streams a unified format image response (GenerateContent style)
func (p *Provider) streamImageResponseUnified(c *gin.Context, prompt string) error {
	// Set SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	// Check if client is still connected before generating image
	select {
	case <-c.Request.Context().Done():
		return nil
	default:
	}

	imageData := p.generator.GenerateImage(prompt)

	// Check if client is still connected before streaming
	select {
	case <-c.Request.Context().Done():
		return nil
	default:
	}

	// Stream image in GenerateContent format with inline_data
	streamChunk := StreamChunk{
		Candidates: []Candidate{
			{
				Content: Content{
					Role: "model",
					Parts: []ContentPart{
						{
							InlineData: &InlineData{
								MimeType: "image/png",
								Data:     imageData,
							},
						},
					},
				},
				Index: 0,
			},
		},
	}

	c.SSEvent("data", streamChunk)

	// Send final chunk with finishReason
	finalChunk := StreamChunk{
		Candidates: []Candidate{
			{
				Content: Content{
					Role:  "model",
					Parts: []ContentPart{},
				},
				Index:        0,
				FinishReason: "STOP",
			},
		},
	}
	c.SSEvent("data", finalChunk)
	c.SSEvent("data", "[DONE]")
	c.Writer.Flush()

	return nil
}

// ValidateRequest validates incoming request
func (p *Provider) ValidateRequest(c *gin.Context) error {
	// Check authentication header
	apiKey := c.GetHeader("x-goog-api-key")
	if apiKey == "" {
		// For mock service, allow empty API key
		// In production, you might want to enforce this
	}

	return nil
}

// extractPrompt extracts text prompt from request
func (p *Provider) extractPrompt(req GenerateContentRequest) string {
	if len(req.Contents) == 0 {
		return ""
	}

	prompt := ""
	for _, content := range req.Contents {
		for _, part := range content.Parts {
			if part.Text != "" {
				prompt += part.Text + " "
			}
		}
	}

	return prompt
}
