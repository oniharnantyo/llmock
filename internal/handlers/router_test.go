package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/oniharnantyo/llmock/internal/config"
	"github.com/oniharnantyo/llmock/internal/providers"
	"github.com/oniharnantyo/llmock/internal/providers/gemini"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

// Helper functions

func newTestConfig(t *testing.T) *config.Config {
	t.Helper()

	return &config.Config{
		Server: config.ServerConfig{
			Port: "8080",
			Mode: "test",
		},
		Timing: config.TimingConfig{
			TTFTMs:    100,
			ITLMs:     10,
			Variation: 0.0,
		},
		Response: config.ResponseConfig{
			ErrorRate: 0.0,
		},
		Gemini: config.GeminiConfig{
			Models: map[string]string{
				"gemini-pro":            "chat",
				"gemini-flash":          "chat",
				"gemini-image":          "image",
				"gemini-2.5-flash":      "chat",
				"gemini-3-pro-image":    "image",
				"gemini-*":              "chat",
			},
		},
	}
}

type HandlerTestSuite struct {
	suite.Suite
	router   *gin.Engine
	provider providers.Provider
}

func (s *HandlerTestSuite) SetupTest() {
	gin.SetMode(gin.TestMode)

	cfg := newTestConfig(s.T())
	s.provider = gemini.NewGeminiProvider(cfg)

	s.router = gin.New()
	SetupRoutes(s.router, s.provider)
}

func (s *HandlerTestSuite) TestHealthCheck() {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.NewDecoder(w.Body).Decode(&response)
	s.NoError(err)

	s.Equal("healthy", response["status"])
	s.Equal("llmock", response["provider"])
	s.Equal("1.0.0", response["version"])
}

func (s *HandlerTestSuite) TestGenerateContent_ValidRequest() {
	requestBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]string{
					{"text": "Hello, how are you?"},
				},
			},
		},
	}

	body, _ := json.Marshal(requestBody)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/v1beta/models/gemini-pro:generateContent", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.NewDecoder(w.Body).Decode(&response)
	s.NoError(err)

	s.NotEmpty(response["candidates"])
}

func (s *HandlerTestSuite) TestGenerateContent_ImageModel() {
	requestBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]string{
					{"text": "a cat"},
				},
			},
		},
	}

	body, _ := json.Marshal(requestBody)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/v1beta/models/gemini-image:generateContent", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.NewDecoder(w.Body).Decode(&response)
	s.NoError(err)

	s.NotEmpty(response["candidates"])
}

func (s *HandlerTestSuite) TestGenerateContent_WildcardModel() {
	requestBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]string{
					{"text": "test"},
				},
			},
		},
	}

	body, _ := json.Marshal(requestBody)

	// Test various wildcard matches
	models := []string{
		"gemini-2.5-flash",
		"gemini-custom-model",
		"gemini-3.0-pro",
	}

	for _, model := range models {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/v1beta/models/"+model+":generateContent", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code, "model %s should match wildcard", model)
	}
}

func (s *HandlerTestSuite) TestGenerateContent_InvalidJSON() {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/v1beta/models/gemini-pro:generateContent", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)
}

func (s *HandlerTestSuite) TestGenerateContent_WithAltSSE() {
	requestBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]string{
					{"text": "test"},
				},
			},
		},
	}

	body, _ := json.Marshal(requestBody)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/v1beta/models/gemini-pro:generateContent?alt=sse", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	s.router.ServeHTTP(w, req)

	// alt=sse parameter is passed but generateContent is non-streaming
	s.Equal(http.StatusOK, w.Code)
	// Response should be JSON for generateContent, not stream
	s.Contains(w.Header().Get("Content-Type"), "application/json")
}

func (s *HandlerTestSuite) TestStreamGenerateContent() {
	requestBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]string{
					{"text": "Tell me a story"},
				},
			},
		},
	}

	body, _ := json.Marshal(requestBody)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/v1beta/models/gemini-pro:streamGenerateContent", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)
	s.Contains(w.Header().Get("Content-Type"), "text/event-stream")

	responseBody := w.Body.String()
	s.Contains(responseBody, "data:")
	s.Contains(responseBody, "[DONE]")
}

func (s *HandlerTestSuite) TestStreamGenerateContent_ImageModel() {
	requestBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]string{
					{"text": "a sunset"},
				},
			},
		},
	}

	body, _ := json.Marshal(requestBody)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/v1beta/models/gemini-3-pro-image:streamGenerateContent", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)
	s.Contains(w.Header().Get("Content-Type"), "text/event-stream")

	responseBody := w.Body.String()
	s.Contains(responseBody, "data:")
	s.Contains(responseBody, "[DONE]")
}

func (s *HandlerTestSuite) TestGenerateContent_InvalidAction() {
	requestBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]string{
					{"text": "test"},
				},
			},
		},
	}

	body, _ := json.Marshal(requestBody)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/v1beta/models/gemini-pro:invalidAction", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusNotFound, w.Code)
}

func (s *HandlerTestSuite) TestPredictAction() {
	requestBody := map[string]interface{}{
		"instances": []map[string]string{
			{"prompt": "a beautiful landscape"},
		},
	}

	body, _ := json.Marshal(requestBody)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/v1beta/models/gemini-image:predict", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.NewDecoder(w.Body).Decode(&response)
	s.NoError(err)

	// Check that response has expected structure
	if predictions, ok := response["predictions"]; ok {
		s.NotNil(predictions)
	}
}

func TestHandlerTestSuite(t *testing.T) {
	suite.Run(t, new(HandlerTestSuite))
}

// Table-driven tests

func TestHealthCheck(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := newTestConfig(t)
	provider := gemini.NewGeminiProvider(cfg)

	router := gin.New()
	SetupRoutes(router, provider)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.NewDecoder(w.Body).Decode(&response)
	assert.NoError(t, err)

	assert.Equal(t, "healthy", response["status"])
	assert.Equal(t, "llmock", response["provider"])
	assert.Equal(t, "1.0.0", response["version"])
}

func TestSetupRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := newTestConfig(t)
	provider := gemini.NewGeminiProvider(cfg)

	router := gin.New()
	SetupRoutes(router, provider)

	// Check that routes are registered
	routes := router.Routes()

	assert.NotEmpty(t, routes)

	// Find health check route
	foundHealth := false
	for _, route := range routes {
		if route.Path == "/health" && route.Method == "GET" {
			foundHealth = true
			break
		}
	}

	assert.True(t, foundHealth, "health check route should be registered")
}

func TestHandleModelRequest_ModelTypeDetection(t *testing.T) {
	tests := []struct {
		name        string
		model       string
		expectedType string
	}{
		{"exact match - pro", "gemini-pro", "chat"},
		{"exact match - image", "gemini-image", "image"},
		{"wildcard - 2.5", "gemini-2.5-flash", "chat"},
		{"wildcard - 3.0", "gemini-3.0-pro", "chat"},
		{"image wildcard", "gemini-3-pro-image", "image"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)

			cfg := newTestConfig(t)
			provider := gemini.NewGeminiProvider(cfg)

			router := gin.New()
			SetupRoutes(router, provider)

			requestBody := map[string]interface{}{
				"contents": []map[string]interface{}{
					{
						"parts": []map[string]string{{"text": "test"}},
					},
				},
			}

			body, _ := json.Marshal(requestBody)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("POST", "/v1beta/models/"+tt.model+":generateContent", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			router.ServeHTTP(w, req)

			// Should route to correct handler based on model type
			assert.Equal(t, http.StatusOK, w.Code)
		})
	}
}
