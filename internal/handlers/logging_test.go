package handlers

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type LoggingMiddlewareTestSuite struct {
	suite.Suite
	router *gin.Engine
}

func (s *LoggingMiddlewareTestSuite) SetupTest() {
	gin.SetMode(gin.TestMode)

	s.router = gin.New()
	s.router.Use(LoggingMiddleware())

	s.router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "test response")
	})

	s.router.POST("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "test response")
	})

	s.router.POST("/stream", func(c *gin.Context) {
		c.Header("Content-Type", "text/event-stream")
		c.String(http.StatusOK, "data: test\n\n")
	})
}

func (s *LoggingMiddlewareTestSuite) TestLoggingMiddleware_LogsRequest() {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)
	s.Equal("test response", w.Body.String())
}

func (s *LoggingMiddlewareTestSuite) TestLoggingMiddleware_WithRequestBody() {
	requestBody := strings.NewReader(`{"test": "data"}`)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/test", requestBody)
	req.Header.Set("Content-Type", "application/json")

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)
}

func (s *LoggingMiddlewareTestSuite) TestLoggingMiddleware_WithStreamingResponse() {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/stream", nil)

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)
	s.Contains(w.Header().Get("Content-Type"), "text/event-stream")
}

func (s *LoggingMiddlewareTestSuite) TestLoggingMiddleware_WithHeaders() {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Custom-Header", "test-value")
	req.Header.Set("Authorization", "Bearer secret-token")

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)
}

func (s *LoggingMiddlewareTestSuite) TestLoggingMiddleware_WithQueryParams() {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test?param1=value1&param2=value2", nil)

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)
}

func TestLoggingMiddlewareTestSuite(t *testing.T) {
	suite.Run(t, new(LoggingMiddlewareTestSuite))
}

// Test formatHeaders
func TestFormatHeaders(t *testing.T) {
	t.Run("no headers", func(t *testing.T) {
		headers := map[string][]string{}
		result := formatHeaders(headers)
		assert.Equal(t, "{}", result)
	})

	t.Run("single header", func(t *testing.T) {
		headers := map[string][]string{
			"Content-Type": {"application/json"},
		}
		result := formatHeaders(headers)
		assert.Equal(t, "{Content-Type: application/json}", result)
	})

	t.Run("multiple headers", func(t *testing.T) {
		headers := map[string][]string{
			"Content-Type": {"application/json"},
			"Accept":       {"text/html", "application/json"},
		}
		result := formatHeaders(headers)
		assert.Contains(t, result, "Content-Type: application/json")
		assert.Contains(t, result, "Accept: text/html, application/json")
	})

	t.Run("authorization header redacted", func(t *testing.T) {
		headers := map[string][]string{
			"Authorization": {"Bearer secret-token"},
		}
		result := formatHeaders(headers)
		assert.Contains(t, result, "Authorization: ***REDACTED***")
	})
}

// Test isStreamingResponse
func TestIsStreamingResponse(t *testing.T) {
	tests := []struct {
		name     string
		setupCtx func() *gin.Context
		expected bool
	}{
		{
			name: "no content type",
			setupCtx: func() *gin.Context {
				c, _ := gin.CreateTestContext(httptest.NewRecorder())
				return c
			},
			expected: false,
		},
		{
			name: "json content type",
			setupCtx: func() *gin.Context {
				w := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(w)
				c.Writer.Header().Set("Content-Type", "application/json")
				return c
			},
			expected: false,
		},
		{
			name: "event-stream content type",
			setupCtx: func() *gin.Context {
				w := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(w)
				c.Writer.Header().Set("Content-Type", "text/event-stream")
				return c
			},
			expected: true,
		},
		{
			name: "event-stream with charset",
			setupCtx: func() *gin.Context {
				w := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(w)
				c.Writer.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
				return c
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := tt.setupCtx()
			result := isStreamingResponse(c)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// Test responseBodyWriter
func TestResponseBodyWriter(t *testing.T) {
	t.Run("empty write", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		body := &responseBodyWriter{
			ResponseWriter: c.Writer,
			body:          &bytes.Buffer{},
		}

		_, err := body.Write([]byte(""))
		assert.NoError(t, err)
		assert.Equal(t, "", body.body.String())
	})

	t.Run("simple write", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		body := &responseBodyWriter{
			ResponseWriter: c.Writer,
			body:          &bytes.Buffer{},
		}

		data := []byte("test data")
		_, err := body.Write(data)
		assert.NoError(t, err)
		assert.Equal(t, "test data", body.body.String())
	})

	t.Run("multiple writes", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		body := &responseBodyWriter{
			ResponseWriter: c.Writer,
			body:          &bytes.Buffer{},
		}

		data := []byte("line1\nline2\n")
		_, err := body.Write(data)
		assert.NoError(t, err)
		assert.Equal(t, "line1\nline2\n", body.body.String())
	})
}

// Test LoggingMiddleware integration
func TestLoggingMiddleware_Integration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(LoggingMiddleware())
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "OK", w.Body.String())
}

func TestLoggingMiddleware_PostRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(LoggingMiddleware())
	router.POST("/test", func(c *gin.Context) {
		body, _ := io.ReadAll(c.Request.Body)
		c.String(http.StatusOK, "Received: "+string(body))
	})

	req := httptest.NewRequest("POST", "/test", strings.NewReader("test payload"))
	req.Header.Set("Content-Type", "text/plain")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "Received: test payload", w.Body.String())
}
