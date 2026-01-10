# llmock

A lightweight, fast LLM mock service built with Go that mimics Google Gemini API behavior. Designed for testing and development to save costs without connecting to real services.

## Features

- **Full Gemini API Compatibility**: Chat completion and image generation
- **Streaming Support**: SSE (Server-Sent Events) for both chat and image generation
- **Realistic Timing**: Configurable TTFT (Time To First Token) and ITL (Inter-Token Latency)
- **Response Realism**: Configurable random response length, delay variation, and markdown formatting for natural mock behavior
- **Dynamic Model Support**: Handles any model name via pattern matching
- **Docker Ready**: Multi-stage builds for efficient containers
- **Configuration Driven**: YAML-based configuration with environment variable overrides

## Supported Models

### Text & Multimodal
- `gemini-3-pro-preview`
- `gemini-3-flash-preview`
- `gemini-2.5-pro`
- `gemini-2.5-flash`
- `gemini-2.5-flash-lite`
- Any `gemini-*` model pattern

### Image Generation
- `gemini-3-pro-image-preview` (Nano Banana Pro)
- `gemini-2.5-flash-image` (Nano Banana)

## Quick Start

```bash
# Clone repository
git clone https://github.com/oniharnantyo/llmock.git
cd llmock

# Start the service (Docker Compose recommended)
docker-compose up -d

# Or run locally (requires Go 1.23+)
./llmock

# Check health
curl http://localhost:8081/health
```

**⚠️ Important:** If you get "bind: address already in use" error, either:
1. Change the port in `configs/config.yaml` from `8081` to another port
2. Kill any existing `llmock` process: `pkill -9 llmock`
3. Clean Go build cache: `go clean -cache` before rebuilding

**Note:** If you get a "bind: address already in use" error, change the port in `configs/config.yaml` or kill any existing processes.

### Using Docker

```bash
# Build the image
docker build -t llmock .

# Run the container
docker run -p 8080:8080 \
  -v $(pwd)/configs:/app/configs:ro \
  -e GIN_MODE=debug \
  llmock
```

### Running Locally

```bash
# Install dependencies
go mod download

# Run the server
go run cmd/server/main.go
```

## API Usage

### Health Check

```bash
curl http://localhost:8080/health
```

Response:
```json
{
  "status": "healthy",
  "provider": "llmock",
  "version": "1.0.0"
}
```

### Chat Completion (Non-streaming)

```bash
curl -X POST http://localhost:8080/v1beta/models/gemini-2.5-pro:generateContent \
  -H "Content-Type: application/json" \
  -d '{
    "contents": [
      {
        "role": "user",
        "parts": [{"text": "What is the capital of France?"}]
      }
    ],
    "generationConfig": {
      "temperature": 0.7,
      "maxOutputTokens": 100
    }
  }'
```

Response:
```json
{
  "candidates": [
    {
      "content": {
        "parts": [{"text": "The capital of France is Paris."}],
        "role": "model"
      },
      "finishReason": "STOP",
      "index": 0,
      "safetyRatings": [
        {
          "category": "HARM_CATEGORY_HARASSMENT",
          "probability": "NEGLIGIBLE"
        },
        {
          "category": "HARM_CATEGORY_HATE_SPEECH",
          "probability": "NEGLIGIBLE"
        },
        {
          "category": "HARM_CATEGORY_SEXUALLY_EXPLICIT",
          "probability": "NEGLIGIBLE"
        },
        {
          "category": "HARM_CATEGORY_DANGEROUS_CONTENT",
          "probability": "NEGLIGIBLE"
        }
      ]
    }
  ],
  "usageMetadata": {
    "promptTokenCount": 8,
    "candidatesTokenCount": 7,
    "totalTokenCount": 15
  }
}
```

### Chat Completion (Streaming)

```bash
curl -X POST http://localhost:8080/v1beta/models/gemini-2.5-pro:streamGenerateContent?alt=sse \
  -H "Content-Type: application/json" \
  -d '{
    "contents": [
      {
        "role": "user",
        "parts": [{"text": "Tell me a joke"}]
      }
    ]
  }'
```

Response (SSE):
```
data: {"candidates":[{"content":{"parts":[{"text":"Why"}],"role":"model"},"index":0}]}

data: {"candidates":[{"content":{"parts":[{"text":" don't"}],"role":"model"},"index":0}]}

data: {"candidates":[{"content":{"parts":[{"text":" scientists"}],"role":"model"},"index":0}]}

data: {"candidates":[{"content":{"parts":[{"text":" trust"}],"role":"model"},"index":0}]}

data: {"candidates":[{"content":{"parts":[{"text":" atoms?"],"role":"model"},"index":0}]}

data: {"candidates":[{"content":{"parts":[],"role":"model"},"index":0,"finishReason":"STOP"}]}

data: [DONE]
```

### Image Generation (Non-streaming) - Generates real PNG images with gradients, patterns, and text overlay - Real PNG Images!

```bash
curl -X POST http://localhost:8080/v1beta/models/gemini-2.5-flash-image:predict \
  -H "Content-Type: application/json" \
  -d '{
    "instances": [
      {
        "prompt": "A cute cat sitting on a windowsill"
      }
    ],
    "parameters": {
      "sampleCount": 1,
      "aspectRatio": "1:1"
    }
  }'
```

Response:
```json
{
  "predictions": [
    {
      "bytesBase64Encoded": "PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmc...",
      "mimeType": "image/svg+xml",
      "safetyAttributes": [
        {
          "name": "safety_rating",
          "score": 0.01,
          "description": "Safe"
        }
      ]
    }
  ]
}
```

### Image Generation (Streaming)

```bash
curl -X POST http://localhost:8080/v1beta/models/gemini-2.5-flash-image:streamPredict?alt=sse \
  -H "Content-Type: application/json" \
  -d '{
    "instances": [
      {
        "prompt": "A futuristic cityscape"
      }
    ]
  }'
```

Response (SSE):
```
data: {"predictions":[{"bytesBase64Encoded":"...","mimeType":"image/svg+xml","safetyAttributes":[...]}]}

data: [DONE]
```

## Configuration

Edit `configs/config.yaml` to customize behavior. The service uses sensible defaults and will work out of the box.

**Note:** If you get a YAML unmarshaling error, run:
```bash
# Kill any running servers
pkill -9 llmock

# Clean Go build cache
go clean -cache

# Rebuild
go build -o llmock ./cmd/server
```

```yaml
server:
  port: "8080"
  mode: "debug"  # debug or release

# Response realism settings
response:
  error_rate: 0.0
  # All text responses are formatted as markdown by default
  # Random response length variation (set to true to enable)
  length_variation: false
  min_words: 30      # Minimum response length in words
  max_words: 500     # Maximum response length in words

# Timing configuration for realistic delays
# TTFT = Time To First Token: The delay before the AI starts responding
# ITL = Inter-Token Latency: Delay between each word during streaming
timing:
  ttft_ms: 150       # Fixed TTFT when min/max not set (150ms = fast response)
  ttft_min_ms: 50    # Minimum TTFT for random delay (50ms = very fast)
  ttft_max_ms: 2000  # Maximum TTFT for random delay (2000ms = 2 second "thinking" pause)
  itl_ms: 10         # Delay between words streaming (10ms per word)
  ttft_std_ms: 20    # TTFT variation amount (±20ms randomness)
  itl_std_ms: 5      # ITL variation amount (±5ms randomness)
  variation: 0.2     # Random variation factor (0.2 = 20% variation)

gemini:
  models:
    gemini-*: chat
    gemini-3-pro-image-preview: image
    gemini-2.5-flash-image: image
```

### Response Realism Enhancements

llmock now supports configurable realism features to make mock responses feel more natural:

#### Structured Markdown Formatting (Always Enabled)

**What it does:** All text responses are formatted with markdown structure (headers, bullet points, sections) just like real LLMs

**Example output:**
```markdown
## Response

**Thank you for your question. Here's a detailed answer.**

### Key Points

- First important point about the topic
- Second key consideration
- Third notable detail

### Details

Additional information and context about your question.

### Summary

This response demonstrates the markdown formatting feature with structured sections.
```

Perfect for testing applications that render markdown (like chat interfaces, documentation systems, etc.)

#### Random Response Length

**What it does:** Makes responses vary in length instead of always being the same size

**How to enable:**
```yaml
response:
  length_variation: true
  min_words: 50      # Minimum response length
  max_words: 300     # Maximum response length
```

**Example behavior:**
- Request 1 → 87 words
- Request 2 → 234 words
- Request 3 → 156 words
- Request 4 → 45 words
- Request 5 → 198 words

Each response is randomly sized within your range, using natural filler phrases to expand text.

#### Enhanced Delay Ranges (TTFT)

**What is TTFT?** TTFT = "Time To First Token" = The delay before the AI starts responding

**Why it matters:** Real LLMs take time to "think" before responding. Instant responses feel fake.

**Visual example:**
```
You send request → [TTFT pause here] → First word appears → rest streams in
                    ↑ This is TTFT (simulated thinking time)
```

**Real TTFT examples:**
- **Fast (50ms):** Nearly instant, like a simple lookup
- **Medium (500ms):** Brief pause, like thinking through a basic question
- **Slow (2000ms):** Longer pause, like processing complex input

**How to configure:**
```yaml
timing:
  ttft_min_ms: 100   # Fastest response: 100ms
  ttft_max_ms: 1500  # Slowest response: 1500ms (1.5 second "thinking" pause)
```

Each request gets a random delay between min and max, creating natural variation.

**Backward compatibility:** If you don't set `ttft_min_ms` and `ttft_max_ms`, the system uses the single `ttft_ms` value (works just like before).

### Environment Variables

- `PORT`: Override server port (default: from config.yaml)
- `GIN_MODE`: Set Gin mode (debug/release)
- `LLMOCK_SERVER_PORT`: Server port
- `LLMOCK_SERVER_MODE`: Server mode (debug/release)
- `LLMOCK_RESPONSE_MIN_WORDS`: Minimum response word count
- `LLMOCK_RESPONSE_MAX_WORDS`: Maximum response word count
- `LLMOCK_RESPONSE_LENGTH_VARIATION`: Enable random length variation (true/false)
- `LLMOCK_TIMING_TTFT_MIN_MS`: Minimum TTFT delay
- `LLMOCK_TIMING_TTFT_MAX_MS`: Maximum TTFT delay

## Architecture

```
llmock/
├── cmd/server/main.go              # Application entry point
├── internal/
│   ├── providers/
│   │   ├── provider.go           # Provider interface
│   │   └── gemini/
│   │       ├── adapter.go        # Gemini implementation
│   │       └── models.go         # Request/response models
│   ├── config/
│   │   └── config.go            # Configuration loading
│   ├── handlers/
│   │   └── router.go            # Route handlers
│   └── responses/
│       └── generator.go          # Response generation
├── configs/
│   └── config.yaml               # Configuration file
├── Dockerfile                    # Docker build
├── docker-compose.yml            # Docker Compose
└── go.mod                       # Go module definition
```

## Testing

### Test Image Generation

The mock service is running and generating real PNG images:

```bash
# Generate an image
curl -X POST http://localhost:8080/v1beta/models/gemini-2.5-flash-image:predict \
  -H "Content-Type: application/json" \
  -d '{"instances":[{"prompt":"A beautiful sunset"}]}' | jq -r '.predictions[0].bytesBase64Encoded' | base64 -d > image.png

# Display response
curl -X POST http://localhost:8080/v1beta/models/gemini-2.5-flash-image:predict \
  -H "Content-Type: application/json" \
  -d '{"instances":[{"prompt":"Test image"}]}'
```

**Note:** The service generates real 512x512 PNG images with gradients, geometric patterns, and text overlay. Same prompts will generate identical images (deterministic based on hash).

### Run Tests (when implemented)

### Real Image Generation

The mock service now generates **real PNG images** instead of SVG placeholders:

**Features:**
- **512x512 pixels** - Standard AI image size
- **PNG format** - With JPEG fallback if needed
- **Gradient backgrounds** - Smooth color transitions
- **Geometric patterns** - Random circles and rectangles
- **Text overlay** - Prompt text embedded in image
- **Deterministic** - Same prompt always generates same image (based on hash)

**Algorithm:**
1. Hash the prompt string for consistency
2. Generate color palette from hash
3. Create gradient background
4. Add geometric patterns (circles, rectangles) based on hash
5. Overlay text from prompt
6. Encode to PNG/JPEG
7. Return as base64

**Example:**
```bash
# Generate an image
curl -X POST http://localhost:8080/v1beta/models/gemini-2.5-flash-image:predict \
  -H "Content-Type: application/json" \
  -d '{"instances":[{"prompt":"A beautiful sunset over mountains"}]}'

# Decode and save the base64 image
# (Result will be a real PNG image, not SVG)
```

### Dynamic Model Support

The service supports any model name that matches the configured patterns:

```bash
# All these work:
curl POST /v1beta/models/gemini-3-pro:generateContent ...
curl POST /v1beta/models/gemini-100-ultra:generateContent ...
curl POST /v1beta/models/gemini-custom-model:generateContent ...
```

### Error Injection

Enable error simulation for testing:

```yaml
response:
  error_rate: 0.1  # 10% of requests will fail with 500 error
```

### Custom Response Timing

Adjust timing to match different latency requirements:

```yaml
timing:
  ttft_ms: 50      # Faster (50ms to first token)
  itl_ms: 5         # Faster inter-token latency
  variation: 0.1      # Less random variation
```

## Development

### Project Structure

- **Provider Interface**: Extensible design for adding new LLM providers
- **Response Generator**: Centralized mock response generation
- **Configuration**: Viper-based config with file + env support
- **Router**: Gin-based with clean route organization

### Adding New Providers

1. Create new provider in `internal/providers/{provider}/`
2. Implement `providers.Provider` interface
3. Add route registration in `handlers/router.go`
4. Add provider-specific configuration in `configs/config.yaml`

### Testing

```bash
# Run tests (when implemented)
go test ./...

# Build
go build -o llmock cmd/server/main.go

# Run
./llmock
```

## Docker Images

### Build

```bash
docker build -t llmock:latest .
```

### Run with Custom Config

```bash
docker run -p 8080:8080 \
  -v ./custom-configs:/app/configs:ro \
  llmock:latest
```

### Production Build

```bash
docker build --build-arg GIN_MODE=release -t llmock:prod .
```

## Limitations

- Mock responses are generated randomly from a predefined set
- Images are placeholder SVG files, not real generated images
- No actual AI processing - purely for testing/development
- Token counting is estimated (rough approximation)

## Roadmap

- [ ] Template-based responses for specific scenarios
- [ ] OpenAI provider support
- [ ] Anthropic provider support
- [ ] Real image generation (using simple algorithms)
- [ ] Advanced token counting with actual tokenizers
- [ ] Response caching for performance
- [ ] Request/response logging
- [ ] Metrics and monitoring

## Contributing

Contributions welcome! Please feel free to submit a Pull Request.

## License

MIT License - see LICENSE file for details

## Support

For issues and questions, please open an issue on GitHub.

---

**Note**: This is a mock service for testing and development purposes. It does not provide actual AI capabilities.
