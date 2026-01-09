## ADDED Requirements

### Requirement: Comprehensive Unit Test Coverage
The system SHALL provide comprehensive unit tests for all core packages with a minimum of 90% code coverage.

#### Scenario: Test coverage meets threshold
- **WHEN** all unit tests are executed with coverage reporting
- **THEN** the overall coverage percentage shall be 90% or higher
- **AND** each package (config, responses, providers, handlers) shall have at least 85% coverage

#### Scenario: Fast test execution
- **WHEN** the complete test suite is executed
- **THEN** all tests shall complete in under 10 seconds
- **AND** no test shall depend on external services or file system state

#### Scenario: Isolated test execution
- **WHEN** tests are run in any order or in parallel
- **THEN** each test shall produce consistent results
- **AND** tests shall not share state or depend on execution order

### Requirement: Configuration Package Tests
The system SHALL include comprehensive tests for the configuration package covering all loading scenarios, validation, and environment variable overrides.

#### Scenario: Load valid configuration from YAML file
- **GIVEN** a valid YAML configuration file exists
- **WHEN** the config is loaded
- **THEN** all values shall be parsed correctly
- **AND** the configuration shall match the file contents

#### Scenario: Fallback to defaults when config file is missing
- **GIVEN** no configuration file exists
- **WHEN** the config is loaded
- **THEN** default values shall be used for all settings
- **AND** no error shall be returned

#### Scenario: Environment variable overrides
- **GIVEN** a configuration file with default values
- **WHEN** environment variables are set (PORT, GIN_MODE, LLMOCK_*)
- **THEN** environment variable values shall override file values
- **AND** unset environment variables shall not affect defaults

#### Scenario: Invalid configuration handling
- **GIVEN** a malformed YAML configuration file
- **WHEN** the config is loaded
- **THEN** an appropriate error shall be returned
- **AND** the error message shall indicate the parsing failure

#### Scenario: Gemini models wildcard matching
- **GIVEN** a configuration with wildcard model patterns (e.g., "gemini-*")
- **WHEN** a model name is matched against patterns
- **THEN** models matching the pattern shall be categorized correctly
- **AND** exact matches shall take precedence over wildcards

### Requirement: Response Generator Tests
The system SHALL include tests for the response generator covering text generation, streaming, image generation, timing simulation, and error injection.

#### Scenario: Text generation returns valid responses
- **GIVEN** a generator instance with a configuration
- **WHEN** GenerateText is called with a prompt
- **THEN** a non-empty response shall be returned
- **AND** the response shall be from the predefined response list
- **AND** the response may include the prompt text

#### Scenario: Streaming generates chunks with delays
- **GIVEN** a generator instance configured with ITL timing
- **WHEN** GenerateStream is called with a prompt
- **THEN** a channel shall be returned
- **AND** text chunks shall be sent through the channel
- **AND** chunks shall be separated by configured ITL delays
- **AND** the channel shall be closed when complete

#### Scenario: Image generation produces valid output
- **GIVEN** a generator instance
- **WHEN** GenerateImage is called with a prompt
- **THEN** a base64-encoded string shall be returned
- **AND** the string shall decode to a valid PNG image
- **AND** the image shall have dimensions 512x512 pixels
- **AND** different prompts shall produce different images

#### Scenario: Deterministic image generation
- **GIVEN** the same prompt string
- **WHEN** GenerateImage is called multiple times
- **THEN** the resulting images shall be identical
- **AND** the base64 output shall be the same across calls

#### Scenario: Timing simulation with variation
- **GIVEN** a generator configured with TTFT of 150ms and 20% variation
- **WHEN** GetTTFT is called multiple times
- **THEN** returned delays shall vary between 120ms and 180ms
- **AND** delays shall follow normal distribution

#### Scenario: Error injection based on configured rate
- **GIVEN** a generator configured with 50% error rate
- **WHEN** ShouldReturnError is called 100 times
- **THEN** approximately 50 calls shall return true
- **AND** the result shall be random but statistically consistent

#### Scenario: Hash string produces deterministic output
- **GIVEN** the same input string
- **WHEN** hashString is called multiple times
- **THEN** the same hash value shall be returned each time
- **AND** different strings shall produce different hashes

#### Scenario: Color generation based on hash
- **GIVEN** a specific hash value
- **WHEN** generateColors is called
- **THEN** an array of 3 colors shall be returned
- **AND** colors shall be RGB format with valid channel values (0-255)
- **AND** the same hash shall produce the same colors

### Requirement: Gemini Provider Tests
The system SHALL include tests for the Gemini provider covering request handling, streaming, image generation, and error scenarios.

#### Scenario: Handle valid chat completion request
- **GIVEN** a Gemini provider instance
- **WHEN** HandleChatRequest receives a valid GenerateContentRequest
- **THEN** a 200 status code shall be returned
- **AND** the response shall include generated text
- **AND** the response shall match Gemini API format
- **AND** usage metadata shall be included

#### Scenario: Handle invalid request body
- **GIVEN** a Gemini provider instance
- **WHEN** HandleChatRequest receives invalid JSON
- **THEN** a 400 status code shall be returned
- **AND** an error response with INVALID_ARGUMENT status shall be included

#### Scenario: Error injection in chat requests
- **GIVEN** a provider with error injection enabled
- **WHEN** HandleChatRequest is called and ShouldReturnError is true
- **THEN** a 500 status code shall be returned
- **AND** an internal error message shall be included

#### Scenario: Handle streaming chat request
- **GIVEN** a Gemini provider instance
- **WHEN** HandleStreamRequest receives a valid request
- **THEN** SSE headers shall be set (Content-Type: text/event-stream)
- **AND** multiple data chunks shall be streamed
- **AND** the final chunk shall include finishReason: STOP
- **AND** a final [DONE] message shall be sent

#### Scenario: Handle client disconnection during stream
- **GIVEN** a streaming request in progress
- **WHEN** the client disconnects (context canceled)
- **THEN** the handler shall stop streaming immediately
- **AND** no error shall be returned

#### Scenario: Handle image generation with legacy format
- **GIVEN** a Gemini provider instance
- **WHEN** HandleImageRequest receives legacy ImageGenerationRequest format
- **THEN** a 200 status code shall be returned
- **AND** the response shall use ImageGenerationResponse format
- **AND** predictions array shall contain base64-encoded image data
- **AND** mimeType shall be image/png

#### Scenario: Handle image generation with unified format
- **GIVEN** a Gemini provider instance
- **WHEN** HandleImageRequest receives GenerateContentRequest format
- **THEN** a 200 status code shall be returned
- **AND** the response shall use GenerateContentResponse format
- **AND** parts shall include inline_data with base64 image
- **AND** mimeType shall be image/png

#### Scenario: Stream image generation with legacy format
- **GIVEN** a Gemini provider instance
- **WHEN** HandleImageStreamRequest receives legacy format request
- **THEN** SSE headers shall be set
- **AND** image shall be streamed as single chunk
- **AND** [DONE] message shall be sent

#### Scenario: Stream image generation with unified format
- **GIVEN** a Gemini provider instance
- **WHEN** HandleImageStreamRequest receives unified format request
- **THEN** SSE headers shall be set
- **AND** image chunk shall include inline_data
- **AND** final chunk shall include finishReason: STOP
- **AND** [DONE] message shall be sent

#### Scenario: Extract prompt from request contents
- **GIVEN** a GenerateContentRequest with multiple contents and parts
- **WHEN** extractPrompt is called
- **THEN** all text parts shall be concatenated
- **AND** non-text parts shall be ignored
- **AND** an empty string shall be returned for empty contents

#### Scenario: Validate request with missing API key
- **GIVEN** a request without x-goog-api-key header
- **WHEN** ValidateRequest is called
- **THEN** the request shall pass validation (mock mode allows empty keys)

### Requirement: Router Handler Tests
The system SHALL include tests for the router handlers covering routing logic, model type detection, wildcard matching, and query parameter handling.

#### Scenario: Health check endpoint
- **GIVEN** the application is running
- **WHEN** GET /health is called
- **THEN** a 200 status code shall be returned
- **AND** the response shall include status: "healthy"
- **AND** the response shall include provider: "llmock"
- **AND** the response shall include version: "1.0.0"

#### Scenario: Route generateContent to chat handler
- **GIVEN** a model configured as "chat" type
- **WHEN** POST /v1beta/models/{model}:generateContent is called
- **THEN** the request shall be routed to HandleChatRequest
- **AND** a chat completion response shall be returned

#### Scenario: Route generateContent to image handler
- **GIVEN** a model configured as "image" type
- **WHEN** POST /v1beta/models/{model}:generateContent is called
- **THEN** the request shall be routed to HandleImageRequest
- **AND** an image generation response shall be returned

#### Scenario: Route streamGenerateContent to stream handler
- **GIVEN** a model configured as "chat" type
- **WHEN** POST /v1beta/models/{model}:streamGenerateContent is called
- **THEN** the request shall be routed to HandleStreamRequest
- **AND** a streaming response shall be returned

#### Scenario: Wildcard model pattern matching
- **GIVEN** a configuration with "gemini-*": "chat"
- **WHEN** a request is made for "gemini-2.5-flash-exp"
- **THEN** the model shall be categorized as "chat" type
- **AND** the request shall be routed appropriately

#### Scenario: Exact model match takes precedence
- **GIVEN** a configuration with both "gemini-*": "chat" and "gemini-pro": "image"
- **WHEN** a request is made for "gemini-pro"
- **THEN** the exact match shall take precedence
- **AND** the model shall be categorized as "image" type

#### Scenario: Alt=sse query parameter triggers streaming
- **GIVEN** a generateContent request with ?alt=sse
- **WHEN** the request is handled
- **THEN** the request shall be treated as a streaming request
- **AND** streaming headers shall be set

#### Scenario: Handle invalid model action
- **GIVEN** a request to /v1beta/models/{model}:invalidAction
- **WHEN** the request is handled
- **THEN** a 404 status code shall be returned
- **AND** an error message shall indicate invalid action

#### Scenario: Legacy predict action routing
- **GIVEN** a POST /v1beta/models/{model}:predict request
- **WHEN** the request is handled
- **THEN** the request shall be routed to HandleImageRequest
- **AND** an image generation response shall be returned

### Requirement: Test Infrastructure and Tooling
The system SHALL provide Makefile targets and utilities for running tests and generating coverage reports.

#### Scenario: Run all unit tests
- **GIVEN** the project is set up with test dependencies
- **WHEN** `make test` is executed
- **THEN** all unit tests shall run
- **AND** a summary of pass/fail results shall be displayed
- **AND** the exit code shall indicate success (0) if all tests pass

#### Scenario: Generate coverage report
- **GIVEN** the project has comprehensive tests
- **WHEN** `make test-coverage` is executed
- **THEN** tests shall run with coverage instrumentation
- **AND** a coverage.out file shall be generated
- **AND** terminal output shall show overall coverage percentage
- **AND** an HTML coverage report shall be generated

#### Scenario: View coverage threshold
- **GIVEN** coverage report is generated
- **WHEN** coverage is below 90%
- **THEN** the output shall clearly indicate the coverage percentage
- **AND** packages below threshold shall be highlighted

#### Scenario: Run specific package tests
- **GIVEN** tests for multiple packages exist
- **WHEN** `go test ./internal/config` is executed
- **THEN** only config package tests shall run
- **AND** results shall be displayed for that package only

### Requirement: Test Documentation
The system SHALL include documentation explaining how to run tests, write new tests, and maintain coverage standards.

#### Scenario: Developer runs tests for first time
- **GIVEN** a new developer joins the project
- **WHEN** they read TESTING.md
- **THEN** they shall understand how to run the test suite
- **AND** they shall know how to generate coverage reports
- **AND** they shall see examples of test patterns

#### Scenario: Developer writes new test
- **GIVEN** a developer needs to add a new feature
- **WHEN** they reference TESTING.md for test patterns
- **THEN** they shall find examples for common test scenarios
- **AND** they shall understand the testing conventions used
- **AND** they shall know how to structure table-driven tests

#### Scenario: Coverage standards communication
- **GIVEN** the project has coverage requirements
- **WHEN** a developer reviews TESTING.md
- **THEN** they shall see the 90% coverage requirement documented
- **AND** they shall understand how to measure coverage
- **AND** they shall know which packages have higher/lower thresholds
