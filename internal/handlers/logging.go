package handlers

import (
	"bytes"
	"io"
	"log"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// responseBodyWriter is a writer that wraps the response writer to capture the response body
type responseBodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

// Write writes the data to both the response and the buffer
func (r *responseBodyWriter) Write(b []byte) (int, error) {
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}

// LoggingMiddleware logs details of each request and response
func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Start timer
		start := time.Now()

		// Read request body
		requestBody := ""
		if c.Request.Body != nil && c.Request.Method != "GET" {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err == nil {
				requestBody = string(bodyBytes)
				// Restore the body for subsequent handlers
				c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			}
		}

		// Log request
		log.Printf("[REQUEST] %s %s", c.Request.Method, c.Request.URL.Path)
		log.Printf("[REQUEST] Headers: %s", formatHeaders(c.Request.Header))
		if requestBody != "" {
			// Truncate large request bodies
			if len(requestBody) > 1000 {
				requestBody = requestBody[:1000] + "... (truncated)"
			}
			log.Printf("[REQUEST] Body: %s", requestBody)
		}

		// Create response writer to capture response body
		w := &responseBodyWriter{
			ResponseWriter: c.Writer,
			body:          bytes.NewBufferString(""),
		}
		c.Writer = w

		// Process request
		c.Next()

		// Calculate duration
		duration := time.Since(start)

		// Log response
		log.Printf("[RESPONSE] Status: %d | Duration: %v", c.Writer.Status(), duration)

		// Log response body for non-streaming responses
		if c.Writer.Status() != 0 && !isStreamingResponse(c) {
			responseBody := w.body.String()
			if responseBody != "" {
				// Truncate large response bodies
				if len(responseBody) > 1000 {
					responseBody = responseBody[:1000] + "... (truncated)"
				}
				log.Printf("[RESPONSE] Body: %s", responseBody)
			}
		}

		// Log errors if any
		if len(c.Errors) > 0 {
			log.Printf("[ERRORS] %v", c.Errors.String())
		}
	}
}

// formatHeaders formats HTTP headers for logging
func formatHeaders(headers map[string][]string) string {
	var result []string
	for key, values := range headers {
		// Skip authorization headers for security
		if strings.ToLower(key) == "authorization" {
			result = append(result, key + ": ***REDACTED***")
		} else {
			result = append(result, key + ": " + strings.Join(values, ", "))
		}
	}
	return "{" + strings.Join(result, "; ") + "}"
}

// isStreamingResponse checks if the response is a streaming response
func isStreamingResponse(c *gin.Context) bool {
	contentType := c.Writer.Header().Get("Content-Type")
	return strings.Contains(contentType, "text/event-stream")
}
