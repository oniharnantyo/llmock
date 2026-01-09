package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Helper functions for config testing

// newTestConfig creates a config for testing with default values
func newTestConfig(t *testing.T) *Config {
	t.Helper()

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	// Write test config
	configContent := `
server:
  port: "8080"
  mode: "test"

timing:
  ttft_ms: 100
  itl_ms: 10
  ttft_std_ms: 10
  itl_std_ms: 5
  variation: 0.1

response:
  default_response: "Test response"
  response_delay: 0
  error_rate: 0.0
  templates: {}

gemini:
  models:
    gemini-pro: "chat"
    gemini-flash: "chat"
    gemini-image: "image"
    gemini-*: "chat"
`
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	require.NoError(t, err)

	// Save current working directory
	originalWd, _ := os.Getwd()
	t.Cleanup(func() {
		os.Chdir(originalWd)
	})

	// Change to temp directory to ensure config is found
	err = os.Chdir(tmpDir)
	require.NoError(t, err)

	// Load config from temp dir
	cfg, err := Load()
	require.NoError(t, err)

	return cfg
}

// newTestConfigWithErrorRate creates config with specific error rate
func newTestConfigWithErrorRate(t *testing.T, errorRate float64) *Config {
	t.Helper()

	cfg := newTestConfig(t)
	cfg.Response.ErrorRate = errorRate
	return cfg
}

// newTestConfigWithTiming creates config with specific timing
func newTestConfigWithTiming(t *testing.T, ttft, itl int) *Config {
	t.Helper()

	cfg := newTestConfig(t)
	cfg.Timing.TTFTMs = ttft
	cfg.Timing.ITLMs = itl
	cfg.Timing.Variation = 0.0 // Disable variation for predictable tests
	return cfg
}

// newTestConfigWithVariation creates config with specific timing variation
func newTestConfigWithVariation(t *testing.T, ttft, itl int, variation float64) *Config {
	t.Helper()

	cfg := newTestConfig(t)
	cfg.Timing.TTFTMs = ttft
	cfg.Timing.ITLMs = itl
	cfg.Timing.Variation = variation
	return cfg
}

func TestLoad_WithValidConfigFile(t *testing.T) {
	cfg := newTestConfig(t)

	assert.NotNil(t, cfg)
	assert.Equal(t, "8080", cfg.Server.Port)
	assert.Equal(t, "test", cfg.Server.Mode)
}

func TestLoad_DefaultValues(t *testing.T) {
	tmpDir := t.TempDir()

	// Change to empty temp directory (no config file)
	originalWd, _ := os.Getwd()
	err := os.Chdir(tmpDir)
	require.NoError(t, err)
	defer os.Chdir(originalWd)

	cfg, err := Load()

	require.NoError(t, err)
	assert.NotNil(t, cfg)

	// Check defaults
	assert.Equal(t, "8080", cfg.Server.Port)
	assert.Equal(t, "debug", cfg.Server.Mode)
	assert.Equal(t, 150, cfg.Timing.TTFTMs)
	assert.Equal(t, 10, cfg.Timing.ITLMs)
}

func TestLoad_EnvironmentVariableOverride(t *testing.T) {
	tests := []struct {
		name          string
		envVar        string
		envValue      string
		expectedPort  string
		expectedMode  string
		setupFunc     func() func()
		validateFunc  func(*testing.T, *Config)
	}{
		{
			name:     "PORT override",
			envVar:   "PORT",
			envValue: "9999",
			setupFunc: func() func() {
				os.Setenv("PORT", "9999")
				return func() { os.Unsetenv("PORT") }
			},
			validateFunc: func(t *testing.T, cfg *Config) {
				assert.Equal(t, "9999", cfg.Server.Port)
			},
		},
		{
			name:     "GIN_MODE override",
			envVar:   "GIN_MODE",
			envValue: "release",
			setupFunc: func() func() {
				os.Setenv("GIN_MODE", "release")
				return func() { os.Unsetenv("GIN_MODE") }
			},
			validateFunc: func(t *testing.T, cfg *Config) {
				assert.Equal(t, "release", cfg.Server.Mode)
			},
		},
		{
			name:     "both PORT and GIN_MODE",
			envVar:   "",
			envValue: "",
			setupFunc: func() func() {
				os.Setenv("PORT", "3000")
				os.Setenv("GIN_MODE", "test")
				return func() {
					os.Unsetenv("PORT")
					os.Unsetenv("GIN_MODE")
				}
			},
			validateFunc: func(t *testing.T, cfg *Config) {
				assert.Equal(t, "3000", cfg.Server.Port)
				assert.Equal(t, "test", cfg.Server.Mode)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cleanup := tt.setupFunc()
			defer cleanup()

			// Create a test in temp directory without config file
			tmpDir := t.TempDir()
			originalWd, _ := os.Getwd()
			err := os.Chdir(tmpDir)
			require.NoError(t, err)
			defer os.Chdir(originalWd)

			cfg, err := Load()
			require.NoError(t, err)

			if tt.validateFunc != nil {
				tt.validateFunc(t, cfg)
			}
		})
	}
}

func TestLoad_MalformedYAML(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	// Write invalid YAML
	err := os.WriteFile(configPath, []byte("invalid: yaml: content: ["), 0644)
	require.NoError(t, err)

	originalWd, _ := os.Getwd()
	err = os.Chdir(tmpDir)
	require.NoError(t, err)
	defer os.Chdir(originalWd)

	_, err = Load()
	assert.Error(t, err)
}

func TestLoad_EmptyConfigFile(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	// Write empty config file
	err := os.WriteFile(configPath, []byte(""), 0644)
	require.NoError(t, err)

	originalWd, _ := os.Getwd()
	err = os.Chdir(tmpDir)
	require.NoError(t, err)
	defer os.Chdir(originalWd)

	cfg, err := Load()
	// Should load with defaults
	assert.NoError(t, err)
	assert.NotNil(t, cfg)
	assert.Equal(t, "8080", cfg.Server.Port)
}

func TestLoad_GeminiModelsMapping(t *testing.T) {
	cfg := newTestConfig(t)

	tests := []struct {
		name     string
		model    string
		expected string
	}{
		{"exact match - pro", "gemini-pro", "chat"},
		{"exact match - flash", "gemini-flash", "chat"},
		{"exact match - image", "gemini-image", "image"},
		{"wildcard match - 2.5", "gemini-2.5-flash", "chat"},
		{"wildcard match - custom", "gemini-custom-model", "chat"},
		{"wildcard match - 3.0", "gemini-3.0-pro", "chat"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			modelType, ok := cfg.Gemini.Models[tt.model]
			if !ok {
				// Try wildcard matching
				for pattern, mt := range cfg.Gemini.Models {
					if len(pattern) > 0 && pattern[len(pattern)-1] == '*' {
						prefix := pattern[:len(pattern)-1]
						if len(tt.model) >= len(prefix) && tt.model[:len(prefix)] == prefix {
							modelType = mt
							break
						}
					}
				}
			}

			if modelType == "" {
				modelType = "chat" // default
			}

			assert.Equal(t, tt.expected, modelType)
		})
	}
}

func TestGet_Singleton(t *testing.T) {
	// Load config
	cfg1 := newTestConfig(t)
	cfg2 := Get()

	// Both should point to the same instance
	assert.Same(t, cfg1, cfg2)
}

func TestConfig_Structures(t *testing.T) {
	cfg := newTestConfig(t)

	// Test ServerConfig
	assert.NotNil(t, cfg.Server)
	assert.NotEmpty(t, cfg.Server.Port)
	assert.NotEmpty(t, cfg.Server.Mode)

	// Test TimingConfig
	assert.NotNil(t, cfg.Timing)
	assert.Greater(t, cfg.Timing.TTFTMs, 0)
	assert.Greater(t, cfg.Timing.ITLMs, 0)
	assert.GreaterOrEqual(t, cfg.Timing.TTFTStdMs, 0)
	assert.GreaterOrEqual(t, cfg.Timing.ITLStdMs, 0)
	assert.Greater(t, cfg.Timing.Variation, 0.0)

	// Test ResponseConfig
	assert.NotNil(t, cfg.Response)
	assert.NotEmpty(t, cfg.Response.DefaultResponse)
	assert.GreaterOrEqual(t, cfg.Response.ResponseDelay, 0)
	assert.GreaterOrEqual(t, cfg.Response.ErrorRate, 0.0)
	// Templates can be nil or initialized, both are acceptable
	if cfg.Response.Templates != nil {
		assert.NotNil(t, cfg.Response.Templates)
	}

	// Test GeminiConfig
	assert.NotNil(t, cfg.Gemini)
	assert.NotNil(t, cfg.Gemini.Models)
}

func TestLoad_WithPartialConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	// Write partial config
	configContent := `
server:
  port: "9090"

timing:
  ttft_ms: 250
`
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	require.NoError(t, err)

	originalWd, _ := os.Getwd()
	err = os.Chdir(tmpDir)
	require.NoError(t, err)
	defer os.Chdir(originalWd)

	cfg, err := Load()
	require.NoError(t, err)

	// Check specified values
	assert.Equal(t, "9090", cfg.Server.Port)
	assert.Equal(t, 250, cfg.Timing.TTFTMs)

	// Check default values for unspecified fields
	assert.Equal(t, "debug", cfg.Server.Mode)
	assert.Equal(t, 10, cfg.Timing.ITLMs)
}

func TestLoad_MultipleConfigPaths(t *testing.T) {
	tests := []struct {
		name        string
		setupFunc   func() string
		shouldLoad  bool
		checkPort   string
	}{
		{
			name: "config in current directory",
			setupFunc: func() string {
				tmpDir := t.TempDir()
				configPath := filepath.Join(tmpDir, "config.yaml")
				os.WriteFile(configPath, []byte("server:\n  port: \"8080\"\n"), 0644)
				os.Chdir(tmpDir)
				return tmpDir
			},
			shouldLoad: true,
			checkPort:  "8080",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := tt.setupFunc()
			defer os.Chdir("/") // Clean up

			cfg, err := Load()

			if tt.shouldLoad {
				assert.NoError(t, err)
				assert.NotNil(t, cfg)
				if tt.checkPort != "" {
					assert.Equal(t, tt.checkPort, cfg.Server.Port)
				}
			} else {
				// Should use defaults
				assert.NoError(t, err)
				assert.NotNil(t, cfg)
			}

			os.RemoveAll(tmpDir)
		})
	}
}

func TestLoad_YAMLModelsWithWildcards(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	// Write config with multiple wildcards
	configContent := `
gemini:
  models:
    "gemini-*": "chat"
    "gemini-pro-*": "chat"
    "gemini-image-*": "image"
    "custom-*": "chat"
`
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	require.NoError(t, err)

	originalWd, _ := os.Getwd()
	err = os.Chdir(tmpDir)
	require.NoError(t, err)
	defer os.Chdir(originalWd)

	cfg, err := Load()
	require.NoError(t, err)

	tests := []struct {
		model    string
		expected string
	}{
		{"gemini-pro", "chat"},
		{"gemini-flash", "chat"},
		{"gemini-pro-experimental", "chat"},
		{"gemini-image-preview", "image"},
		{"custom-model", "chat"},
	}

	for _, tt := range tests {
		t.Run(tt.model, func(t *testing.T) {
			modelType, ok := cfg.Gemini.Models[tt.model]
			if !ok {
				// Try wildcard matching
				for pattern, mt := range cfg.Gemini.Models {
					if len(pattern) > 0 && pattern[len(pattern)-1] == '*' {
						prefix := pattern[:len(pattern)-1]
						if len(tt.model) >= len(prefix) && tt.model[:len(prefix)] == prefix {
							modelType = mt
							break
						}
					}
				}
			}

			if modelType == "" {
				modelType = "chat"
			}

			assert.Equal(t, tt.expected, modelType, "model %s should be %s", tt.model, tt.expected)
		})
	}
}

// Table-driven test for timing config variations
func TestTimingConfig_Variations(t *testing.T) {
	tests := []struct {
		name            string
		ttft            int
		itl             int
		variation       float64
		expectedMinTTFT int
		expectedMaxTTFT int
	}{
		{
			name:            "low variation",
			ttft:            100,
			itl:             10,
			variation:       0.1,
			expectedMinTTFT: 90,
			expectedMaxTTFT: 110,
		},
		{
			name:            "high variation",
			ttft:            100,
			itl:             10,
			variation:       0.5,
			expectedMinTTFT: 50,
			expectedMaxTTFT: 150,
		},
		{
			name:            "no variation",
			ttft:            200,
			itl:             20,
			variation:       0.0,
			expectedMinTTFT: 200,
			expectedMaxTTFT: 200,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := newTestConfigWithVariation(t, tt.ttft, tt.itl, tt.variation)

			assert.NotNil(t, cfg.Timing)
			assert.Equal(t, tt.ttft, cfg.Timing.TTFTMs)
			assert.Equal(t, tt.itl, cfg.Timing.ITLMs)
			assert.Equal(t, tt.variation, cfg.Timing.Variation)
		})
	}
}

func TestResponseConfig_ErrorRate(t *testing.T) {
	tests := []struct {
		name      string
		errorRate float64
		valid     bool
	}{
		{"zero error rate", 0.0, true},
		{"low error rate", 0.1, true},
		{"medium error rate", 0.5, true},
		{"high error rate", 0.9, true},
		{"full error rate", 1.0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := newTestConfigWithErrorRate(t, tt.errorRate)

			assert.Equal(t, tt.errorRate, cfg.Response.ErrorRate)
			if tt.valid {
				assert.GreaterOrEqual(t, cfg.Response.ErrorRate, 0.0)
				assert.LessOrEqual(t, cfg.Response.ErrorRate, 1.0)
			}
		})
	}
}
