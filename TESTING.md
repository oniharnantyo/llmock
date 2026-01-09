# Testing Guide

This document explains how to run and write tests for the llmock project.

## Running Tests

### Run All Tests
```bash
make test
```

### Run Tests with Verbose Output
```bash
make test-verbose
```

### Run Tests with Coverage Report
```bash
make test-coverage
```
This generates:
- `coverage.out` - Coverage data file
- `coverage.html` - HTML coverage report (open in browser to view)

### Run Specific Package Tests
```bash
make test-package PKG=./internal/config
make test-package PKG=./internal/responses
make test-package PKG=./internal/providers/gemini
make test-package PKG=./internal/handlers
```

### Run Tests with Race Detector
```bash
make test-race
```

### Verify Coverage Meets 90% Threshold
```bash
make check-coverage
```

### Clean Test Artifacts
```bash
make clean
```

## Test Organization

Tests are organized by package and co-located with source files using Go's standard `_test.go` suffix:

```
internal/
├── config/
│   ├── config.go
│   └── config_test.go          # Configuration loading tests
├── responses/
│   ├── generator.go
│   └── generator_test.go       # Response generation tests
├── providers/
│   ├── provider.go
│   └── provider_test.go        # Provider interface tests
├── providers/gemini/
│   ├── adapter.go
│   ├── models.go
│   └── adapter_test.go         # Gemini provider tests
└── handlers/
    ├── router.go
    ├── logging.go
    ├── router_test.go          # Routing tests
    └── logging_test.go         # Middleware tests
```

## Test Conventions

### Using Testify

We use `github.com/stretchr/testify` for assertions:

```go
import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/suite"
)

// Simple assertions
func TestFunction(t *testing.T) {
    result := MyFunction()
    assert.NoError(t, err)
    assert.Equal(t, "expected", result)
    assert.NotEmpty(t, result)
}

// Test suites
type MyTestSuite struct {
    suite.Suite
    setup *MyStruct
}

func (s *MyTestSuite) SetupTest() {
    // Runs before each test method
    s.setup = NewMyStruct()
}

func (s *MyTestSuite) TestSomething() {
    result := s.setup.DoSomething()
    s.Equal("expected", result)
}

func TestMyTestSuite(t *testing.T) {
    suite.Run(t, new(MyTestSuite))
}
```

### Table-Driven Tests

For functions with multiple scenarios, use table-driven tests:

```go
func TestGenerateText(t *testing.T) {
    tests := []struct {
        name   string
        input  string
        check  func(*testing.T, string)
    }{
        {
            name:  "simple prompt",
            input: "hello",
            check: func(t *testing.T, result string) {
                assert.NotEmpty(t, result)
                assert.Greater(t, len(result), 10)
            },
        },
        {
            name:  "empty prompt",
            input: "",
            check: func(t *testing.T, result string) {
                assert.NotEmpty(t, result)
            },
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := GenerateText(tt.input)
            tt.check(t, result)
        })
    }
}
```

### HTTP Handler Testing

For HTTP handlers, use `httptest`:

```go
func TestHandler(t *testing.T) {
    gin.SetMode(gin.TestMode)

    router := gin.New()
    SetupRoutes(router, provider)

    requestBody := map[string]interface{}{
        "contents": []map[string]interface{}{
            {
                "parts": []map[string]string{{"text": "test"}},
            },
        },
    }

    body, _ := json.Marshal(requestBody)
    req := httptest.NewRequest("POST", "/endpoint", bytes.NewBuffer(body))
    req.Header.Set("Content-Type", "application/json")

    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    assert.Equal(t, http.StatusOK, w.Code)

    var response map[string]interface{}
    err := json.NewDecoder(w.Body).Decode(&response)
    assert.NoError(t, err)

    // Validate response
    assert.NotEmpty(t, response["data"])
}
```

### Test Helpers

Each package has its own `newTestConfig(t *testing.T)` helper for creating test configuration:

```go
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
            Variation: 0.0, // Disable variation for predictable tests
        },
        Response: config.ResponseConfig{
            ErrorRate: 0.0,
        },
        // ... other fields
    }
}
```

**Important:** Use `t.Helper()` in test helper functions to get correct line numbers in test failures.

## Coverage Requirements

The project requires **90%+ code coverage** across all packages.

Current coverage by package:
- `internal/config`: 90.2% ✓
- `internal/responses`: 98.1% ✓
- `internal/handlers`: 75.3%
- `internal/providers/gemini`: 70.3%

### Viewing Coverage

Generate and view HTML coverage report:
```bash
make test-coverage
open coverage.html
```

This shows an interactive HTML report highlighting:
- Green lines: Covered by tests
- Red lines: Not covered by tests

### Coverage by Function

View coverage by function:
```bash
go tool cover -func=coverage.out | grep -E "(config|responses|handlers|providers)"
```

## Writing New Tests

When adding new tests:

1. **Test the public API** - Test exported functions and methods
2. **Test edge cases** - Empty inputs, nil values, error conditions
3. **Test table-driven** - Use table-driven tests for multiple scenarios
4. **Keep tests fast** - Tests should run in under 10 seconds total
5. **Make tests deterministic** - Seed random generators, use fixed timing configs

### Example Test Template

```go
package mypackage

import (
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/suite"
)

func TestMyFunction(t *testing.T) {
    t.Run("success case", func(t *testing.T) {
        result := MyFunction("valid input")
        assert.Equal(t, "expected", result)
    })

    t.Run("error case", func(t *testing.T) {
        result := MyFunction("")
        assert.Empty(t, result)
    })
}

// For more complex test suites
type MyFeatureTestSuite struct {
    suite.Suite
    feature *MyFeature
}

func (s *MyFeatureTestSuite) SetupTest() {
    s.feature = NewMyFeature()
}

func (s *MyFeatureTestSuite) TearDownTest() {
    // Cleanup if needed
}

func (s *MyFeatureTestSuite) TestBasicOperation() {
    result := s.feature.DoSomething()
    s.NotNil(result)
}

func TestMyFeatureTestSuite(t *testing.T) {
    suite.Run(t, new(MyFeatureTestSuite))
}
```

## Test Coverage Goals

When writing tests for a new package, aim for:

- **90%+ coverage** of exported functions
- **100% coverage** of critical paths (request handling, response generation)
- **Edge case coverage**: empty inputs, nil values, error conditions
- **Happy path**: Normal operation scenarios

## Continuous Integration

The test suite is designed to be fast enough for CI/CD:
- All tests complete in under 10 seconds
- No external dependencies required
- Tests can run in parallel
- Deterministic results (no flaky tests)

## Troubleshooting

### Tests Fail with Import Cycle
If you get an import cycle error when adding tests:
- Create package-local test helpers (e.g., `newTestConfig`) in the test file itself
- Don't import from `internal/testutil` if it creates a cycle
- Keep test utilities in the same package being tested

### Tests Are Flaky (Non-Deterministic)
If tests fail randomly:
- Check for random number generation - seed it in tests
- Check for timing-dependent tests - use fixed timing configs
- Check for concurrent access - make tests isolated

### Coverage Is Low
To improve coverage:
1. Identify uncovered lines: `go tool cover -func=coverage.out | grep package`
2. Add tests for uncovered functions
3. Add edge case tests
4. Add error path tests

## Resources

- [Go Testing Guide](https://golang.org/doc/tutorial/add-a-test)
- [Testify Assertions](https://github.com/stretchr/testify/blob/master/assert/assertions.go)
- [Table Driven Tests](https://dave.cheney.net/2019/05/07/prefer-table-driven-tests)
