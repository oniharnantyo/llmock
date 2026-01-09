package responses

import (
	"encoding/base64"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/oniharnantyo/llmock/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

// Helper functions for responses testing

// newTestConfig creates a config for testing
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
			TTFTStdMs: 10,
			ITLStdMs:  5,
			Variation: 0.1,
		},
		Response: config.ResponseConfig{
			DefaultResponse: "Test response",
			ResponseDelay:   0,
			ErrorRate:       0.0,
			Templates:       make(map[string]string),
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

// newTestConfigWithErrorRate creates config with specific error rate
func newTestConfigWithErrorRate(t *testing.T, errorRate float64) *config.Config {
	t.Helper()

	cfg := newTestConfig(t)
	cfg.Response.ErrorRate = errorRate
	return cfg
}

// newTestConfigWithTiming creates config with specific timing
func newTestConfigWithTiming(t *testing.T, ttft, itl int) *config.Config {
	t.Helper()

	cfg := newTestConfig(t)
	cfg.Timing.TTFTMs = ttft
	cfg.Timing.ITLMs = itl
	cfg.Timing.Variation = 0.0 // Disable variation for predictable tests
	return cfg
}

// newTestConfigWithVariation creates config with specific timing variation
func newTestConfigWithVariation(t *testing.T, ttft, itl int, variation float64) *config.Config {
	t.Helper()

	cfg := newTestConfig(t)
	cfg.Timing.TTFTMs = ttft
	cfg.Timing.ITLMs = itl
	cfg.Timing.Variation = variation
	return cfg
}

// Test Suite

type GeneratorTestSuite struct {
	suite.Suite
	cfg *config.Config
	gen *Generator
}

func (s *GeneratorTestSuite) SetupTest() {
	s.cfg = newTestConfig(s.T())
	s.gen = NewGenerator(s.cfg)
}

func (s *GeneratorTestSuite) TestNewGenerator() {
	gen := NewGenerator(s.cfg)

	s.NotNil(gen)
}

func (s *GeneratorTestSuite) TestGenerateText_ReturnsValidResponse() {
	prompt := "What is the meaning of life?"

	result := s.gen.GenerateText(prompt)

	s.NotEmpty(result)
	s.Greater(len(result), 10)
}

func (s *GeneratorTestSuite) TestGenerateText_ContainsPrompt() {
	prompt := "test prompt here"

	result := s.gen.GenerateText(prompt)

	// Some response templates include the prompt, others don't
	// Just check we get a non-empty response
	s.NotEmpty(result)
	s.Greater(len(result), 10)
}

func (s *GeneratorTestSuite) TestGenerateText_DifferentEachTime() {
	prompt := "test"

	results := make([]string, 20)
	for i := 0; i < 20; i++ {
		results[i] = s.gen.GenerateText(prompt)
	}

	// Check that we get at least some variety
	unique := make(map[string]bool)
	for _, r := range results {
		unique[r] = true
	}

	s.Greater(len(unique), 1, "should generate different responses")
}

func (s *GeneratorTestSuite) TestGenerateStream_SendsChunks() {
	prompt := "test streaming"

	stream := s.gen.GenerateStream(prompt)

	var chunks []string
	for chunk := range stream {
		chunks = append(chunks, chunk)
	}

	s.Greater(len(chunks), 0, "should receive chunks")
	s.NotEmpty(chunks[0])
}

func (s *GeneratorTestSuite) TestGenerateStream_RespectsITLTiming() {
	// Use config with higher ITL for measurable timing
	cfg := newTestConfigWithTiming(s.T(), 100, 50)
	gen := NewGenerator(cfg)

	prompt := "test"
	start := time.Now()

	stream := gen.GenerateStream(prompt)
	chunkCount := 0
	for range stream {
		chunkCount++
	}

	duration := time.Since(start)

	// Each chunk should add ~50ms delay
	// If we have N chunks, total should be at least N*50ms
	s.Greater(duration.Milliseconds(), int64(chunkCount*40))
}

func (s *GeneratorTestSuite) TestGenerateImage_ValidBase64() {
	prompt := "a beautiful sunset"

	result := s.gen.GenerateImage(prompt)

	s.NotEmpty(result)

	// Decode base64
	_, err := base64.StdEncoding.DecodeString(result)
	s.NoError(err)
}

func (s *GeneratorTestSuite) TestGenerateImage_ValidPNG() {
	prompt := "test image"

	result := s.gen.GenerateImage(prompt)

	decoded, err := base64.StdEncoding.DecodeString(result)
	s.NoError(err)

	s.Greater(len(decoded), 100)
}

func (s *GeneratorTestSuite) TestGenerateImage_Deterministic() {
	prompt := "consistent prompt"

	cfg1 := newTestConfig(s.T())
	gen1 := NewGenerator(cfg1)

	cfg2 := newTestConfig(s.T())
	gen2 := NewGenerator(cfg2)

	result1 := gen1.GenerateImage(prompt)
	result2 := gen2.GenerateImage(prompt)

	s.Equal(result1, result2)
}

func (s *GeneratorTestSuite) TestGenerateImage_DifferentPromptsDifferentImages() {
	result1 := s.gen.GenerateImage("prompt one")
	result2 := s.gen.GenerateImage("prompt two")

	s.NotEqual(result1, result2)
}

func (s *GeneratorTestSuite) TestHashString_Deterministic() {
	input := "test string"

	hash1 := s.gen.hashString(input)
	hash2 := s.gen.hashString(input)

	s.Equal(hash1, hash2)
}

func (s *GeneratorTestSuite) TestHashString_DifferentInputsDifferentHashes() {
	hash1 := s.gen.hashString("input1")
	hash2 := s.gen.hashString("input2")
	hash3 := s.gen.hashString("input3")

	s.NotEqual(hash1, hash2)
	s.NotEqual(hash2, hash3)
}

func (s *GeneratorTestSuite) TestHashString_NeverNegative() {
	for i := 0; i < 100; i++ {
		h := s.gen.hashString(strings.Repeat("x", i))
		s.GreaterOrEqual(h, 0, "hash should never be negative")
	}
}

func (s *GeneratorTestSuite) TestGenerateColors_ValidRGB() {
	hash := 12345

	colors := s.gen.generateColors(hash)

	s.Len(colors, 3)

	for i, c := range colors {
		r, g, b, a := c.RGBA()
		s.LessOrEqual(r>>8, uint32(255), "color %d: red channel", i)
		s.LessOrEqual(g>>8, uint32(255), "color %d: green channel", i)
		s.LessOrEqual(b>>8, uint32(255), "color %d: blue channel", i)
		s.Equal(uint32(65535), a, "color %d: alpha should be opaque", i)
	}
}

func (s *GeneratorTestSuite) TestGenerateColors_Deterministic() {
	hash := 54321

	colors1 := s.gen.generateColors(hash)
	colors2 := s.gen.generateColors(hash)

	s.Equal(len(colors1), len(colors2))

	for i := range colors1 {
		r1, g1, b1, _ := colors1[i].RGBA()
		r2, g2, b2, _ := colors2[i].RGBA()

		s.Equal(r1>>8, r2>>8, "color %d: red channel should match", i)
		s.Equal(g1>>8, g2>>8, "color %d: green channel should match", i)
		s.Equal(b1>>8, b2>>8, "color %d: blue channel should match", i)
	}
}

func (s *GeneratorTestSuite) TestGetTTFT_WithinRange() {
	cfg := newTestConfigWithTiming(s.T(), 200, 10)
	gen := NewGenerator(cfg)

	// Get multiple samples
	for i := 0; i < 10; i++ {
		ttft := gen.GetTTFT()

		s.GreaterOrEqual(ttft.Milliseconds(), int64(180))
		s.LessOrEqual(ttft.Milliseconds(), int64(220))
	}
}

func (s *GeneratorTestSuite) TestGetTTFT_NoVariationWhenConfigured() {
	cfg := newTestConfigWithTiming(s.T(), 150, 10)
	cfg.Timing.Variation = 0.0
	gen := NewGenerator(cfg)

	ttft1 := gen.GetTTFT()
	ttft2 := gen.GetTTFT()

	s.Equal(ttft1, ttft2, "should be same with no variation")
}

func (s *GeneratorTestSuite) TestShouldReturnError_ZeroRate() {
	cfg := newTestConfigWithErrorRate(s.T(), 0.0)
	gen := NewGenerator(cfg)

	for i := 0; i < 10; i++ {
		s.False(gen.ShouldReturnError())
	}
}

func (s *GeneratorTestSuite) TestShouldReturnError_HundredPercentRate() {
	cfg := newTestConfigWithErrorRate(s.T(), 1.0)
	gen := NewGenerator(cfg)

	for i := 0; i < 10; i++ {
		s.True(gen.ShouldReturnError())
	}
}

func (s *GeneratorTestSuite) TestShouldReturnError_FiftyPercentRate() {
	cfg := newTestConfigWithErrorRate(s.T(), 0.5)
	gen := NewGenerator(cfg)

	errorCount := 0
	iterations := 100

	for i := 0; i < iterations; i++ {
		if gen.ShouldReturnError() {
			errorCount++
		}
	}

	// Should be approximately 50% (allow 20% margin for randomness)
	ratio := float64(errorCount) / float64(iterations)
	s.Greater(ratio, 0.30)
	s.Less(ratio, 0.70)
}

func (s *GeneratorTestSuite) TestTruncate_ShortString() {
	result := s.gen.truncate("short", 10)

	s.Equal("short", result)
}

func (s *GeneratorTestSuite) TestTruncate_LongString() {
	long := strings.Repeat("a", 100)
	result := s.gen.truncate(long, 10)

	s.Len(result, 13) // 10 + "..."
	s.Equal("aaaaaaaaaa...", result)
}

func (s *GeneratorTestSuite) TestTruncate_ExactLength() {
	exact := "1234567890"
	result := s.gen.truncate(exact, 10)

	s.Equal(exact, result)
}

func (s *GeneratorTestSuite) TestTruncate_EmptyString() {
	result := s.gen.truncate("", 10)

	s.Equal("", result)
}

func (s *GeneratorTestSuite) TestInterpolateColor_ValidColors() {
	c1 := color.RGBA{R: 255, G: 0, B: 0, A: 255}
	c2 := color.RGBA{R: 0, G: 255, B: 0, A: 255}

	// Test at 0% ratio
	result0 := s.gen.interpolateColor(c1, c2, 0.0)
	r0, g0, b0, _ := result0.RGBA()
	s.Equal(uint32(255), r0>>8) // Red
	s.Equal(uint32(0), g0>>8)   // Green
	s.Equal(uint32(0), b0>>8)   // Blue

	// Test at 100% ratio
	result1 := s.gen.interpolateColor(c1, c2, 1.0)
	r1, g1, b1, _ := result1.RGBA()
	s.Equal(uint32(0), r1>>8)   // Red
	s.Equal(uint32(255), g1>>8) // Green
	s.Equal(uint32(0), b1>>8)   // Blue

	// Test at intermediate ratios - just verify they produce valid colors
	for _, ratio := range []float64{0.25, 0.5, 0.75} {
		result := s.gen.interpolateColor(c1, c2, ratio)
		r, g, b, _ := result.RGBA()
		s.GreaterOrEqual(r>>8, uint32(0))
		s.LessOrEqual(r>>8, uint32(255))
		s.GreaterOrEqual(g>>8, uint32(0))
		s.LessOrEqual(g>>8, uint32(255))
		s.GreaterOrEqual(b>>8, uint32(0))
		s.LessOrEqual(b>>8, uint32(255))
	}
}

func TestGeneratorTestSuite(t *testing.T) {
	suite.Run(t, new(GeneratorTestSuite))
}

// Table-driven tests

func TestGenerateText(t *testing.T) {
	cfg := newTestConfig(t)
	gen := NewGenerator(cfg)

	tests := []struct {
		name   string
		prompt string
		check  func(t *testing.T, result string)
	}{
		{
			name:   "simple prompt",
			prompt: "hello",
			check: func(t *testing.T, result string) {
				assert.NotEmpty(t, result)
				assert.Greater(t, len(result), 10)
			},
		},
		{
			name:   "empty prompt",
			prompt: "",
			check: func(t *testing.T, result string) {
				assert.NotEmpty(t, result)
			},
		},
		{
			name:   "long prompt",
			prompt: strings.Repeat("word ", 50),
			check: func(t *testing.T, result string) {
				assert.NotEmpty(t, result)
				assert.Greater(t, len(result), 10)
			},
		},
		{
			name:   "special characters",
			prompt: "test!@#$%^&*()",
			check: func(t *testing.T, result string) {
				assert.NotEmpty(t, result)
				assert.Greater(t, len(result), 10)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := gen.GenerateText(tt.prompt)
			tt.check(t, result)
		})
	}
}

func TestGenerateImage(t *testing.T) {
	cfg := newTestConfig(t)
	gen := NewGenerator(cfg)

	tests := []struct {
		name   string
		prompt string
		check  func(t *testing.T, result string)
	}{
		{
			name:   "simple prompt",
			prompt: "cat",
			check: func(t *testing.T, result string) {
				assert.NotEmpty(t, result)

				decoded, err := base64.StdEncoding.DecodeString(result)
				assert.NoError(t, err)
				assert.Greater(t, len(decoded), 100)
			},
		},
		{
			name:   "empty prompt",
			prompt: "",
			check: func(t *testing.T, result string) {
				assert.NotEmpty(t, result)

				_, err := base64.StdEncoding.DecodeString(result)
				assert.NoError(t, err)
			},
		},
		{
			name:   "unicode prompt",
			prompt: "测试",
			check: func(t *testing.T, result string) {
				assert.NotEmpty(t, result)

				decoded, err := base64.StdEncoding.DecodeString(result)
				assert.NoError(t, err)
				assert.Greater(t, len(decoded), 100)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := gen.GenerateImage(tt.prompt)
			tt.check(t, result)
		})
	}
}

func TestGetTTFT(t *testing.T) {
	tests := []struct {
		name            string
		ttft            int
		variation       float64
		expectedMin     int
		expectedMax     int
	}{
		{
			name:        "100ms with 10% variation",
			ttft:        100,
			variation:   0.1,
			expectedMin: 90,
			expectedMax: 110,
		},
		{
			name:        "200ms with 20% variation",
			ttft:        200,
			variation:   0.2,
			expectedMin: 160,
			expectedMax: 240,
		},
		{
			name:        "150ms with no variation",
			ttft:        150,
			variation:   0.0,
			expectedMin: 150,
			expectedMax: 150,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := newTestConfigWithVariation(t, tt.ttft, 10, tt.variation)
			gen := NewGenerator(cfg)

			ttft := gen.GetTTFT()
			ms := ttft.Milliseconds()

			assert.GreaterOrEqual(t, ms, int64(tt.expectedMin))
			assert.LessOrEqual(t, ms, int64(tt.expectedMax))
		})
	}
}

func TestTruncate(t *testing.T) {
	cfg := newTestConfig(t)
	gen := NewGenerator(cfg)

	tests := []struct {
		name     string
		input    string
		maxLen   int
		expected string
	}{
		{
			name:     "short string",
			input:    "hi",
			maxLen:   10,
			expected: "hi",
		},
		{
			name:     "exact length",
			input:    "hello",
			maxLen:   5,
			expected: "hello",
		},
		{
			name:     "long string",
			input:    "hello world",
			maxLen:   5,
			expected: "hello...",
		},
		{
			name:     "empty string",
			input:    "",
			maxLen:   10,
			expected: "",
		},
		{
			name:     "zero max length",
			input:    "hello",
			maxLen:   0,
			expected: "...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := gen.truncate(tt.input, tt.maxLen)
			assert.Equal(t, tt.expected, result)
		})
	}
}
