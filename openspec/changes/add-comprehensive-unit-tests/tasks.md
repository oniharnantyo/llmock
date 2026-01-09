# Implementation Tasks

## 1. Testing Infrastructure Setup
- [ ] 1.1 Review and add testing dependencies to go.mod (testify/assert for assertions, httptest for HTTP testing)
- [ ] 1.2 Update Makefile with test targets (test, test-coverage, test-verbose)
- [ ] 1.3 Create test configuration helper for isolated test environments
- [ ] 1.4 Set up coverage reporting configuration (coverprofile, coverage.html output)

## 2. Configuration Package Tests (internal/config)
- [ ] 2.1 Test config loading with valid YAML file
- [ ] 2.2 Test config loading with missing/invalid file (fallback to defaults)
- [ ] 2.3 Test environment variable overrides (PORT, GIN_MODE, LLMOCK_*)
- [ ] 2.4 Test default configuration values are correctly set
- [ ] 2.5 Test loadGeminiModelsFromYAML with various model configurations
- [ ] 2.6 Test Get() function returns singleton instance
- [ ] 2.7 Test config edge cases (empty files, malformed YAML, etc.)

## 3. Response Generator Tests (internal/responses)
- [ ] 3.1 Test GenerateText returns valid responses from predefined list
- [ ] 3.2 Test GenerateStream produces correct channel behavior
- [ ] 3.3 Test GenerateStream respects ITL timing delays
- [ ] 3.4 Test GenerateImage produces valid base64-encoded PNG data
- [ ] 3.5 Test hashString produces deterministic hashes
- [ ] 3.6 Test generateColors creates consistent color palettes
- [ ] 3.7 Test drawGradient creates proper gradient backgrounds
- [ ] 3.8 Test interpolateColor produces accurate color transitions
- [ ] 3.9 Test addPatterns adds geometric patterns deterministically
- [ ] 3.10 Test drawCircle renders circles correctly
- [ ] 3.11 Test GetTTFT returns timing within expected range
- [ ] 3.12 Test getITL returns timing within expected range
- [ ] 3.13 Test ShouldReturnError respects configured error rate
- [ ] 3.14 Test truncate function handles edge cases (empty strings, max length)

## 4. Gemini Provider Tests (internal/providers/gemini)
- [ ] 4.1 Test NewGeminiProvider creates provider with config
- [ ] 4.2 Test Name() returns "gemini"
- [ ] 4.3 Test HandleChatRequest with valid request body
- [ ] 4.4 Test HandleChatRequest with invalid JSON returns 400 error
- [ ] 4.5 Test HandleChatRequest with error injection enabled
- [ ] 4.6 Test HandleChatRequest returns proper response structure
- [ ] 4.7 Test HandleStreamRequest sets SSE headers correctly
- [ ] 4.8 Test HandleStreamRequest streams chunks properly
- [ ] 4.9 Test HandleStreamRequest handles client disconnection
- [ ] 4.10 Test HandleImageRequest with legacy format (instances)
- [ ] 4.11 Test HandleImageRequest with unified format (contents)
- [ ] 4.12 Test HandleImageRequest returns valid base64 image data
- [ ] 4.13 Test HandleImageStreamRequest streams legacy format correctly
- [ ] 4.14 Test HandleImageStreamRequest streams unified format correctly
- [ ] 4.15 Test extractPrompt extracts text from Contents array
- [ ] 4.16 Test extractPrompt handles empty Contents gracefully
- [ ] 4.17 Test ValidateRequest allows empty API key (mock mode)

## 5. Router Handler Tests (internal/handlers)
- [ ] 5.1 Test healthCheck returns 200 with proper status
- [ ] 5.2 Test SetupRoutes registers health check endpoint
- [ ] 5.3 Test SetupRoutes registers model wildcard routes
- [ ] 5.4 Test handleModelRequest parses model name and action correctly
- [ ] 5.5 Test handleModelRequest routes generateContent to chat handler
- [ ] 5.6 Test handleModelRequest routes streamGenerateContent to stream handler
- [ ] 5.7 Test handleModelRequest routes image models to image handlers
- [ ] 5.8 Test handleModelRequest handles wildcard model patterns
- [ ] 5.9 Test handleModelRequest respects alt=sse query parameter
- [ ] 5.10 Test handleModelNameError returns 404 with proper error format
- [ ] 5.11 Test handleModelRequest handles predict and streamPredict actions

## 6. Models and Request/Response Tests (internal/providers/gemini/models)
- [ ] 6.1 Test GenerateContentRequest JSON marshaling/unmarshaling
- [ ] 6.2 Test GenerateContentResponse JSON structure
- [ ] 6.3 Test ErrorResponse JSON structure
- [ ] 6.4 Test StreamChunk JSON serialization for SSE
- [ ] 6.5 Test ImageGenerationRequest structure
- [ ] 6.6 Test ImageGenerationResponse structure
- [ ] 6.7 Test all required fields are present and typed correctly

## 7. Integration Tests
- [ ] 7.1 Test end-to-end chat completion flow
- [ ] 7.2 Test end-to-end streaming chat completion flow
- [ ] 7.3 Test end-to-end image generation flow
- [ ] 7.4 Test end-to-end streaming image generation flow
- [ ] 7.5 Test error handling across request/response cycle
- [ ] 7.6 Test timing simulation (TTFT and ITL delays)
- [ ] 7.7 Test concurrent request handling

## 8. Coverage Validation
- [ ] 8.1 Run initial coverage report to identify gaps
- [ ] 8.2 Add tests for any uncovered code paths
- [ ] 8.3 Verify overall coverage meets or exceeds 90%
- [ ] 8.4 Ensure no critical paths are below 80% coverage
- [ ] 8.5 Generate coverage HTML report for review

## 9. Documentation
- [ ] 9.1 Create TESTING.md with test execution instructions
- [ ] 9.2 Document test organization and structure
- [ ] 9.3 Add examples for writing new tests
- [ ] 9.4 Document coverage requirements and how to measure
- [ ] 9.5 Update README.md with testing section

## 10. Validation and Cleanup
- [ ] 10.1 Ensure all tests pass consistently (run 10+ times)
- [ ] 10.2 Verify tests are fast (complete in under 10 seconds)
- [ ] 10.3 Check for test interdependencies (tests should be isolated)
- [ ] 10.4 Run `go vet` and `go fmt` on all test files
- [ ] 10.5 Final coverage validation with report generation
