# Project Context

## Purpose
llmock is a lightweight, fast LLM mock service built with Go that mimics Google Gemini API behavior. It's designed specifically for testing and development purposes to save costs by avoiding real API calls while maintaining full API compatibility.

**Key Goals:**
- Provide complete Gemini API compatibility for testing
- Support both chat completion and image generation endpoints
- Enable realistic timing simulation (TTFT and ITL)
- Support streaming via Server-Sent Events (SSE)
- Generate real PNG images with deterministic patterns
- Support dynamic model names through pattern matching
- Offer Docker-ready deployment with efficient containers
- Provide YAML-based configuration with environment variable overrides

## Tech Stack
- **Go 1.25.0** - Primary language
- **Gin** - Web framework for HTTP routing
- **Viper** - Configuration management
- **Imaging** - Image processing library for PNG/JPEG generation
- **YAML** - Configuration parsing
- **Docker** - Container runtime with multi-stage builds
- **Make** - Build automation

## Project Conventions

### Code Style
- Follows standard Go formatting and idioms (`gofmt` style)
- Interface-based design for extensibility
- Clear separation of concerns: handlers, providers, and generators
- Configuration-driven behavior via YAML and environment variables
- RESTful API conventions with proper HTTP methods

### Architecture Patterns
- **Clean Architecture** with Provider Pattern
- **Internal/External Separation**: `internal/` contains all business logic
- **Provider Interface**: Abstract interface for different LLM providers
- **Dependency Injection**: Providers are injected into handlers
- **Middleware**: Custom logging middleware for request tracking
- **Dynamic Routing**: Wildcard patterns for flexible model name matching

**Project Structure:**
```
llmock/
├── cmd/server/main.go              # Application entry point
├── internal/
│   ├── config/                     # Configuration management
│   ├── handlers/                   # HTTP handlers and middleware
│   ├── providers/                  # Provider interface and implementations
│   └── responses/                  # Mock response generation
├── configs/config.yaml             # YAML configuration
├── Dockerfile                      # Multi-stage Docker build
└── docker-compose.yml              # Docker Compose orchestration
```

### Testing Strategy
Currently, there is **no formal testing framework implemented**. Testing is done manually via curl commands and direct API calls. The Makefile includes a test target, but actual tests have not yet been written.

**Planned Testing Approach:**
- Unit tests for response generators
- Integration tests for API endpoints
- Error injection tests for edge cases

### Git Workflow
**Not initialized as a Git repository** - the project has no version control setup currently. No CI/CD, branch protections, or git hooks are configured.

## Domain Context
llmock serves as a **testing and development tool** for applications integrating with Google's Gemini API. It provides a realistic mock environment that simulates:

- **Chat Completions**: Text-based responses with streaming support
- **Image Generation**: Real PNG images generated deterministically from prompt hashes
- **Timing Simulation**: Configurable Time To First Token (TTFT) and Inter-Token Latency (ITL)
- **Error Injection**: Test error handling scenarios

**Key Mock Capabilities:**
- Dynamic model name support (e.g., `gemini-pro`, `gemini-2.0-flash`)
- Server-Sent Events (SSE) for streaming responses
- Configurable delays and error rates
- Pattern-based model type mapping (chat vs image generation)

## Important Constraints
- **API Compatibility**: Must maintain compatibility with Google Gemini API contract
- **Performance**: Fast response times despite mocking delays
- **No External Dependencies**: Self-contained service with no database or external API calls
- **Docker Ready**: Must support efficient containerized deployment
- **Configuration Flexibility**: All behavior must be configurable via YAML or environment variables

## External Dependencies
- **No external APIs** - Completely self-contained mock service
- **No databases** - Uses in-memory storage only
- **Google Gemini API** - API to mimic (no direct dependency, only compatibility layer)
- **Docker** - Optional deployment environment
- **No external monitoring/logging services** - Uses standard output for logs
