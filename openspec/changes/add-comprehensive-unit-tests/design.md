# Testing Architecture Design

## Context
The llmock project is a Go-based mock Gemini API service that currently lacks any formal testing infrastructure. The project consists of four main packages:

- **config**: Configuration loading and management (Viper + YAML)
- **responses**: Mock response generation (text, streaming, images)
- **providers/gemini**: Gemini API implementation (request handling, SSE streaming)
- **handlers**: HTTP routing and middleware (Gin framework)

**Constraints:**
- Must use Go's standard testing framework (testing package)
- Should minimize external dependencies
- Tests must be fast and deterministic
- Cannot rely on external services during tests
- Must achieve 90%+ code coverage

## Goals / Non-Goals

**Goals:**
- Comprehensive unit test coverage for all core packages
- Table-driven tests for functions with multiple input scenarios
- HTTP testing using httptest for handlers and providers
- Isolated test environments with fixture configurations
- Coverage reporting and validation tooling
- Fast execution (all tests complete in under 10 seconds)

**Non-Goals:**
- End-to-end system tests with real HTTP servers
- Performance benchmarks (can be added later)
- Integration with external monitoring services
- Complex mocking frameworks (prefer simple test doubles)
- Property-based testing (standard tests are sufficient)

## Decisions

### 1. Testing Framework and Dependencies

**Decision:** Use Go's standard `testing` package + `testify/assert` for assertions

**Rationale:**
- Go's standard library is sufficient and idiomatic
- `testify/assert` provides readable assertions without complexity
- Avoids heavy mocking frameworks that add maintenance burden
- `httptest` package from stdlib for HTTP handler testing

**Alternatives considered:**
- **gomock**: Too complex for current needs, generates mocks that may become stale
- **ginkgo**: Adds BDD syntax that deviates from Go idioms
- **No external libraries**: Possible but assertions become verbose and hard to read

### 2. Test Organization

**Decision:** Co-locate test files with source files using `_test.go` suffix

**Structure:**
```
internal/
├── config/
│   ├── config.go
│   └── config_test.go
├── responses/
│   ├── generator.go
│   └── generator_test.go
├── providers/
│   ├── provider.go
│   └── provider_test.go
└── handlers/
    ├── router.go
    └── router_test.go
```

**Rationale:**
- Follows Go community conventions
- Easy to find tests for specific code
- Simplifies package-level testing (can access unexported functions)

### 3. Test Data and Fixtures

**Decision:** Create test fixtures in `internal/testutil` package

**Components:**
- `testutil/config.go`: Helper functions for test configuration
- `testutil/fixtures.go`: Sample request/response objects
- `testdata/`: Directory for YAML config files

**Rationale:**
- Avoids duplication across test files
- Centralizes test data management
- Makes tests more maintainable

### 4. HTTP Testing Strategy

**Decision:** Use `httptest` for handler and provider testing

**Approach:**
- Create test server using `httptest.NewServer()`
- Make HTTP requests to test server
- Validate response status, headers, and body
- Test streaming responses with chunked reading

**Example:**
```go
func TestHandleChatRequest(t *testing.T) {
    router := setupTestRouter()
    server := httptest.NewServer(router)
    defer server.Close()

    resp, err := http.Post(server.URL+"/v1beta/models/gemini-pro:generateContent", ...)
    assert.NoError(t, err)
    assert.Equal(t, 200, resp.StatusCode)
}
```

### 5. Coverage Strategy

**Decision:** Use Go's built-in coverage tools with 90% threshold

**Tools:**
- `go test -coverprofile=coverage.out` for coverage collection
- `go tool cover -html=coverage.out` for HTML reports
- Makefile targets for convenience

**Coverage Targets:**
- Overall: 90%
- config package: 95% (deterministic, isolated)
- responses package: 90% (complex image generation logic)
- providers package: 90% (critical API compatibility)
- handlers package: 85% (some Gin framework internals)

### 6. Test Isolation

**Decision:** Each test must be completely independent

**Requirements:**
- No shared state between tests
- Create fresh instances in each test
- Use temporary directories for file operations
- Reset configuration before each test
- Seed random number generator deterministically

**Implementation:**
```go
func setUp(t *testing.T) *Config {
    t.Helper()
    // Create temp config file
    // Load config with test overrides
    // Return config for test use
}
```

### 7. Table-Driven Testing

**Decision:** Use table-driven tests for functions with multiple scenarios

**Format:**
```go
func TestHashString(t *testing.T) {
    tests := []struct {
        name string
        input string
        want int
    }{
        {"empty string", "", 0},
        {"simple", "hello", 99162222},
        {"special chars", "!@#$%", 12345},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := hashString(tt.input)
            assert.Equal(t, tt.want, got)
        })
    }
}
```

**Benefits:**
- Clear test cases
- Easy to add new scenarios
- Failure messages show which case failed

## Risks / Trade-offs

### Risk: Image Generation Tests May Be Slow
**Mitigation:** Mock the image generation in most tests, only test full generation in a few integration tests

### Risk: Randomness in Response Generation
**Mitigation:** Seed random number generator in tests with fixed value for deterministic results

### Risk: SSE Streaming Tests Are Complex
**Mitigation:** Use helper functions to consume streams and validate chunks; test both success and client disconnection scenarios

### Risk: Configuration Singleton Pattern
**Mitigation:** Reset singleton state in test setup; use dependency injection where possible

### Risk: Coverage May Be Hard to Achieve on Error Paths
**Mitigation:** Use error injection testing patterns; create scenarios that trigger all error branches

## Test Implementation Patterns

### Pattern 1: Config Package Tests
```go
func TestLoad(t *testing.T) {
    t.Run("with valid config file", func(t *testing.T) {
        // Set up test config file
        // Load config
        // Assert values match expectations
    })
    t.Run("with missing file uses defaults", func(t *testing.T) {
        // Remove config file
        // Load config
        // Assert defaults are set
    })
}
```

### Pattern 2: Generator Tests
```go
func TestGenerateText(t *testing.T) {
    cfg := setupTestConfig()
    gen := NewGenerator(cfg)

    result := gen.GenerateText("test prompt")

    assert.NotEmpty(t, result)
    assert.Contains(t, result, "test prompt")
}
```

### Pattern 3: Handler Tests
```go
func TestHandleChatRequest(t *testing.T) {
    router := setupTestRouter()
    server := httptest.NewServer(router)
    defer server.Close()

    body := `{"contents":[{"parts":[{"text":"hello"}]}]}`
    resp := makeRequest(server.URL, body)

    assert.Equal(t, 200, resp.StatusCode)
}
```

### Pattern 4: Streaming Tests
```go
func TestHandleStreamRequest(t *testing.T) {
    router := setupTestRouter()
    server := httptest.NewServer(router)
    defer server.Close()

    resp := makeStreamRequest(server.URL)
    chunks := readStream(resp)

    assert.Greater(t, len(chunks), 0)
    assert.Equal(t, "text/event-stream", resp.Header.Get("Content-Type"))
}
```

## Migration Plan

No migration needed - this is greenfield testing infrastructure.

**Steps:**
1. Add testing dependencies to go.mod
2. Update Makefile with test targets
3. Create testutil package
4. Write tests for one package completely (e.g., config)
5. Validate coverage and patterns
6. Apply patterns to remaining packages
7. Achieve 90% coverage
8. Document testing approach

**Rollback:** If testing approach proves problematic, test files can be removed without affecting production code.

## Open Questions

1. **Should we add benchmarks?**
   - **Decision:** Not in scope for this change, can be added later based on performance needs

2. **Should we use a test container for integration tests?**
   - **Decision:** No, current scope is unit tests only. Integration tests can be added separately.

3. **Should we enforce coverage in CI/CD?**
   - **Decision:** Not decided yet (no CI/CD currently). Coverage validation will be manual via Makefile target.

4. **How to handle timing-dependent tests (TTFT, ITL)?**
   - **Decision:** Test that delays are within expected ranges, not exact values. Use short delays in tests.

5. **Should we test image generation output correctness?**
   - **Decision:** Only test that output is valid base64 and decodable. Visual correctness is out of scope.
