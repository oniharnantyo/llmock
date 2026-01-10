package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// ServerConfig represents server configuration
type ServerConfig struct {
	Port string
	Mode string
}

// TimingConfig represents timing configuration for realistic delays
type TimingConfig struct {
	TTFTMs    int     `mapstructure:"ttft_ms"`      // Time to first token
	TTFTMinMs int     `mapstructure:"ttft_min_ms"`  // Minimum TTFT for range-based delays
	TTFTMaxMs int     `mapstructure:"ttft_max_ms"`  // Maximum TTFT for range-based delays
	ITLMs     int     `mapstructure:"itl_ms"`       // Inter-token latency
	TTFTStdMs int     `mapstructure:"ttft_std_ms"`  // TTFT variation
	ITLStdMs  int     `mapstructure:"itl_std_ms"`   // ITL variation
	Variation float64 `mapstructure:"variation"`    // Random variation factor
}

// ResponseConfig represents response configuration
type ResponseConfig struct {
	DefaultResponse string            `mapstructure:"default_response"`
	ResponseDelay   int               `mapstructure:"response_delay"`
	ErrorRate       float64           `mapstructure:"error_rate"`
	Templates       map[string]string `mapstructure:"templates"`
	MinWords        int               `mapstructure:"min_words"`
	MaxWords        int               `mapstructure:"max_words"`
	LengthVariation bool              `mapstructure:"length_variation"`
}

// GeminiConfig represents Gemini-specific configuration
type GeminiConfig struct {
	Models map[string]string `mapstructure:"models"`
}

// Config represents application configuration
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Timing   TimingConfig   `mapstructure:"timing"`
	Response ResponseConfig `mapstructure:"response"`
	Gemini   GeminiConfig   `mapstructure:"gemini"`
}

var cfg *Config

// Load loads configuration from file and environment variables
func Load() (*Config, error) {
	v := viper.New()

	// Set defaults
	setDefaults(v)

	// Configure Viper
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("./configs")
	v.AddConfigPath(".")
	v.AddConfigPath("/app/configs")

	// Enable environment variable support
	v.SetEnvPrefix("LLMOCK")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Read config file
	if err := v.ReadInConfig(); err != nil {
		var configFileNotFoundError viper.ConfigFileNotFoundError
		if !errors.As(err, &configFileNotFoundError) {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
		// Config file not found, use defaults
	}

	// Manually read gemini models from the raw YAML to avoid Viper's dot delimiter issue
	if v.ConfigFileUsed() != "" {
		if err := loadGeminiModelsFromYAML(v.ConfigFileUsed(), v); err != nil {
			// If we can't load gemini models, continue with defaults
			fmt.Printf("Warning: could not load gemini models from config: %v\n", err)
		}
	}

	// Unmarshal config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	// Override with environment variables if present
	if port := os.Getenv("PORT"); port != "" {
		cfg.Server.Port = port
	}
	if mode := os.Getenv("GIN_MODE"); mode != "" {
		cfg.Server.Mode = mode
	}

	return cfg, nil
}

// loadGeminiModelsFromYAML manually loads the gemini.models section from the YAML file
func loadGeminiModelsFromYAML(configFile string, v *viper.Viper) error {
	data, err := os.ReadFile(configFile)
	if err != nil {
		return err
	}

	var rawConfig map[string]interface{}
	if err := yaml.Unmarshal(data, &rawConfig); err != nil {
		return err
	}

	// Navigate to gemini.models
	if gemini, ok := rawConfig["gemini"].(map[string]interface{}); ok {
		if models, ok := gemini["models"].(map[string]interface{}); ok {
			// Convert to map[string]string and set in viper
			modelsMap := make(map[string]string)
			for k, val := range models {
				if strVal, ok := val.(string); ok {
					modelsMap[k] = strVal
				} else {
					modelsMap[k] = fmt.Sprintf("%v", val)
				}
			}
			v.Set("gemini.models", modelsMap)
		}
	}

	return nil
}

// setDefaults sets default configuration values
func setDefaults(v *viper.Viper) {
	// Server defaults
	v.SetDefault("server.port", "8080")
	v.SetDefault("server.mode", "debug")

	// Timing defaults (realistic for testing)
	v.SetDefault("timing.ttft_ms", 150)       // 150ms to first token
	v.SetDefault("timing.ttft_min_ms", 50)    // Minimum TTFT for range-based delays
	v.SetDefault("timing.ttft_max_ms", 2000)  // Maximum TTFT for range-based delays
	v.SetDefault("timing.itl_ms", 10)         // 10ms between tokens
	v.SetDefault("timing.ttft_std_ms", 20)    // 20ms variation
	v.SetDefault("timing.itl_std_ms", 5)      // 5ms variation
	v.SetDefault("timing.variation", 0.2)     // 20% random variation

	// Response defaults
	v.SetDefault("response.default_response", "This is a mock response from llmock.")
	v.SetDefault("response.response_delay", 0)
	v.SetDefault("response.error_rate", 0.0)
	v.SetDefault("response.min_words", 30)            // Minimum response length (words)
	v.SetDefault("response.max_words", 500)           // Maximum response length (words)
	v.SetDefault("response.length_variation", false)  // Opt-in for random length

	// Gemini defaults
	v.SetDefault("gemini.models", map[string]interface{}{
		"gemini-*":                   "chat",
		"gemini-3-pro-preview":       "chat",
		"gemini-3-flash-preview":     "chat",
		"gemini-2.5-pro":             "chat",
		"gemini-2.5-flash":           "chat",
		"gemini-2.5-flash-lite":      "chat",
		"gemini-3-pro-image-preview": "image",
		"gemini-2.5-flash-image":     "image",
	})
}

// Get returns the loaded configuration
func Get() *Config {
	return cfg
}
