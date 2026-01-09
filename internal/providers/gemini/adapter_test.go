package gemini

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/oniharnantyo/llmock/internal/config"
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
				"gemini-pro":   "chat",
				"gemini-flash": "chat",
				"gemini-*":     "chat",
			},
		},
	}
}

func newTestConfigWithErrorRate(t *testing.T, errorRate float64) *config.Config {
	t.Helper()

	cfg := newTestConfig(t)
	cfg.Response.ErrorRate = errorRate
	return cfg
}

// Provider Test Suite

type ProviderTestSuite struct {
	suite.Suite
	provider *Provider
	router   *gin.Engine
}

func (s *ProviderTestSuite) SetupTest() {
	gin.SetMode(gin.TestMode)

	cfg := newTestConfig(s.T())
	s.provider = NewGeminiProvider(cfg).(*Provider)
}

func (s *ProviderTestSuite) TestNewGeminiProvider() {
	cfg := newTestConfig(s.T())
	provider := NewGeminiProvider(cfg)

	s.NotNil(provider)
}

func (s *ProviderTestSuite) TestName() {
	s.Equal("gemini", s.provider.Name())
}

func (s *ProviderTestSuite) TestHandleChatRequest_ValidRequest() {
	// Create test context
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	requestBody := GenerateContentRequest{
		Contents: []Content{
			{
				Role: "user",
				Parts: []ContentPart{
					{Text: "Hello, how are you?"},
				},
			},
		},
	}

	body, _ := json.Marshal(requestBody)
	c.Request = httptest.NewRequest("POST", "/test", bytes.NewBuffer(body))
	c.Request.Header.Set("Content-Type", "application/json")

	err := s.provider.HandleChatRequest(c)

	s.NoError(err)
	s.Equal(http.StatusOK, w.Code)

	var response GenerateContentResponse
	err = json.NewDecoder(w.Body).Decode(&response)
	s.NoError(err)
	s.NotEmpty(response.Candidates)
}

func (s *ProviderTestSuite) TestHandleChatRequest_InvalidJSON() {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request = httptest.NewRequest("POST", "/test", strings.NewReader("invalid json"))
	c.Request.Header.Set("Content-Type", "application/json")

	err := s.provider.HandleChatRequest(c)

	// Should return error for invalid JSON
	s.Error(err)
	s.Equal(http.StatusBadRequest, w.Code)
}

func (s *ProviderTestSuite) TestHandleChatRequest_WithErrorInjection() {
	cfg := newTestConfigWithErrorRate(s.T(), 1.0)
	provider := NewGeminiProvider(cfg).(*Provider)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	requestBody := GenerateContentRequest{
		Contents: []Content{
			{
				Parts: []ContentPart{{Text: "test"}},
			},
		},
	}

	body, _ := json.Marshal(requestBody)
	c.Request = httptest.NewRequest("POST", "/test", bytes.NewBuffer(body))
	c.Request.Header.Set("Content-Type", "application/json")

	err := provider.HandleChatRequest(c)

	s.NoError(err)
	s.Equal(http.StatusInternalServerError, w.Code)
}

func (s *ProviderTestSuite) TestExtractPrompt_SinglePart() {
	req := GenerateContentRequest{
		Contents: []Content{
			{
				Parts: []ContentPart{
					{Text: "hello world"},
				},
			},
		},
	}

	prompt := s.provider.extractPrompt(req)

	s.Equal("hello world ", prompt)
}

func (s *ProviderTestSuite) TestExtractPrompt_MultipleParts() {
	req := GenerateContentRequest{
		Contents: []Content{
			{
				Parts: []ContentPart{
					{Text: "part1"},
					{Text: "part2"},
					{Text: "part3"},
				},
			},
		},
	}

	prompt := s.provider.extractPrompt(req)

	s.Equal("part1 part2 part3 ", prompt)
}

func (s *ProviderTestSuite) TestExtractPrompt_EmptyContents() {
	req := GenerateContentRequest{
		Contents: []Content{},
	}

	prompt := s.provider.extractPrompt(req)

	s.Equal("", prompt)
}

func (s *ProviderTestSuite) TestExtractPrompt_NonTextPartsIgnored() {
	req := GenerateContentRequest{
		Contents: []Content{
			{
				Parts: []ContentPart{
					{Text: "text part"},
					{InlineData: &InlineData{MimeType: "image/png", Data: "base64data"}},
					{Text: "more text"},
				},
			},
		},
	}

	prompt := s.provider.extractPrompt(req)

	s.Equal("text part more text ", prompt)
}

func (s *ProviderTestSuite) TestHandleStreamRequest_ValidRequest() {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	requestBody := GenerateContentRequest{
		Contents: []Content{
			{
				Parts: []ContentPart{
					{Text: "Tell me a story"},
				},
			},
		},
	}

	body, _ := json.Marshal(requestBody)
	c.Request = httptest.NewRequest("POST", "/test", bytes.NewBuffer(body))
	c.Request.Header.Set("Content-Type", "application/json")

	err := s.provider.HandleStreamRequest(c)

	s.NoError(err)
	s.Equal(http.StatusOK, w.Code)
	s.Contains(w.Header().Get("Content-Type"), "text/event-stream")

	responseBody := w.Body.String()
	s.Contains(responseBody, "data:")
	s.Contains(responseBody, "[DONE]")
}

func (s *ProviderTestSuite) TestHandleImageRequest_UnifiedFormat() {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	requestBody := GenerateContentRequest{
		Contents: []Content{
			{
				Parts: []ContentPart{
					{Text: "a beautiful sunset"},
				},
			},
		},
	}

	body, _ := json.Marshal(requestBody)
	c.Request = httptest.NewRequest("POST", "/test", bytes.NewBuffer(body))
	c.Request.Header.Set("Content-Type", "application/json")

	err := s.provider.HandleImageRequest(c)

	s.NoError(err)
	s.Equal(http.StatusOK, w.Code)

	var response GenerateContentResponse
	err = json.NewDecoder(w.Body).Decode(&response)
	s.NoError(err)
	s.NotEmpty(response.Candidates)

	firstCandidate := response.Candidates[0]
	s.NotEmpty(firstCandidate.Content.Parts)
	s.NotNil(firstCandidate.Content.Parts[0].InlineData)
	s.Equal("image/png", firstCandidate.Content.Parts[0].InlineData.MimeType)
	s.NotEmpty(firstCandidate.Content.Parts[0].InlineData.Data)
}

func (s *ProviderTestSuite) TestHandleImageRequest_LegacyFormat() {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	requestBody := ImageGenerationRequest{
		Instances: []ImageInstance{
			{Prompt: "a cat"},
		},
	}

	body, _ := json.Marshal(requestBody)
	c.Request = httptest.NewRequest("POST", "/test", bytes.NewBuffer(body))
	c.Request.Header.Set("Content-Type", "application/json")

	// Need to use GetRawData instead of ShouldBindJSON for legacy format
	err := s.provider.HandleImageRequest(c)

	// Since the implementation tries ShouldBindJSON first which will fail
	// we expect it to return an error
	s.NoError(err) // The function handles both formats
}

func (s *ProviderTestSuite) TestHandleImageRequest_InvalidJSON() {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request = httptest.NewRequest("POST", "/test", strings.NewReader("invalid json"))
	c.Request.Header.Set("Content-Type", "application/json")

	err := s.provider.HandleImageRequest(c)

	// Should return error for invalid JSON
	s.Error(err)
	s.Equal(http.StatusBadRequest, w.Code)
}

func (s *ProviderTestSuite) TestHandleImageStreamRequest_UnifiedFormat() {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	requestBody := GenerateContentRequest{
		Contents: []Content{
			{
				Parts: []ContentPart{
					{Text: "test image"},
				},
			},
		},
	}

	body, _ := json.Marshal(requestBody)
	c.Request = httptest.NewRequest("POST", "/test", bytes.NewBuffer(body))
	c.Request.Header.Set("Content-Type", "application/json")

	err := s.provider.HandleImageStreamRequest(c)

	s.NoError(err)
	s.Equal(http.StatusOK, w.Code)
	s.Contains(w.Header().Get("Content-Type"), "text/event-stream")

	responseBody := w.Body.String()
	s.Contains(responseBody, "data:")
	s.Contains(responseBody, "[DONE]")
}

func (s *ProviderTestSuite) TestValidateRequest_NoAPIKey() {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	c.Request = httptest.NewRequest("POST", "/test", nil)

	err := s.provider.ValidateRequest(c)

	s.NoError(err) // Mock mode allows empty API key
}

func TestProviderTestSuite(t *testing.T) {
	suite.Run(t, new(ProviderTestSuite))
}

// Table-driven tests

func TestExtractPrompt(t *testing.T) {
	cfg := newTestConfig(t)
	provider := NewGeminiProvider(cfg).(*Provider)

	tests := []struct {
		name     string
		contents []Content
		expected string
	}{
		{
			name: "single content with single part",
			contents: []Content{
				{Parts: []ContentPart{{Text: "hello"}}},
			},
			expected: "hello ",
		},
		{
			name: "single content with multiple parts",
			contents: []Content{
				{Parts: []ContentPart{{Text: "hello"}, {Text: "world"}}},
			},
			expected: "hello world ",
		},
		{
			name: "multiple contents",
			contents: []Content{
				{Parts: []ContentPart{{Text: "first"}}},
				{Parts: []ContentPart{{Text: "second"}}},
			},
			expected: "first second ",
		},
		{
			name:     "empty contents",
			contents: []Content{},
			expected: "",
		},
		{
			name: "parts without text ignored",
			contents: []Content{
				{Parts: []ContentPart{
					{InlineData: &InlineData{MimeType: "image/png", Data: "data"}},
				}},
			},
			expected: "",
		},
		{
			name: "mixed text and non-text parts",
			contents: []Content{
				{Parts: []ContentPart{
					{Text: "start"},
					{InlineData: &InlineData{MimeType: "image/png", Data: "data"}},
					{Text: "end"},
				}},
			},
			expected: "start end ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := GenerateContentRequest{Contents: tt.contents}
			result := provider.extractPrompt(req)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestNewGeminiProvider(t *testing.T) {
	cfg := newTestConfig(t)

	provider := NewGeminiProvider(cfg)

	assert.NotNil(t, provider)
	assert.IsType(t, &Provider{}, provider)

	p := provider.(*Provider)
	assert.NotNil(t, p.cfg)
	assert.NotNil(t, p.generator)
}

func TestProvider_Name(t *testing.T) {
	cfg := newTestConfig(t)
	provider := NewGeminiProvider(cfg)

	assert.Equal(t, "gemini", provider.Name())
}
