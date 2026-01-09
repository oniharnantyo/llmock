package testutil

import (
	"bytes"
	"encoding/json"
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

// AssertJSON asserts that two JSON strings are equivalent
func AssertJSON(t *testing.T, expected, actual string) {
	t.Helper()

	var exp, act interface{}
	require.NoError(t, json.Unmarshal([]byte(expected), &exp))
	require.NoError(t, json.Unmarshal([]byte(actual), &act))
	require.Equal(t, exp, act)
}

// ParseJSONBody parses JSON response body
func ParseJSONBody(t *testing.T, body io.Reader) map[string]interface{} {
	t.Helper()

	var result map[string]interface{}
	err := json.NewDecoder(body).Decode(&result)
	require.NoError(t, err)
	return result
}

// MarshalJSON marshals an object to JSON with error handling
func MarshalJSON(t *testing.T, v interface{}) []byte {
	t.Helper()

	data, err := json.Marshal(v)
	require.NoError(t, err)
	return data
}

// CreateTestRequestBody creates a JSON request body for testing
func CreateTestRequestBody(t *testing.T, contents []map[string]interface{}) []byte {
	t.Helper()

	request := map[string]interface{}{
		"contents": contents,
	}
	return MarshalJSON(t, request)
}

// CreateSimpleChatRequest creates a simple chat completion request
func CreateSimpleChatRequest(t *testing.T, text string) []byte {
	t.Helper()

	contents := []map[string]interface{}{
		{
			"role": "user",
			"parts": []map[string]string{
				{"text": text},
			},
		},
	}
	return CreateTestRequestBody(t, contents)
}

// CreateImageRequest creates a simple image generation request
func CreateImageRequest(t *testing.T, prompt string) []byte {
	t.Helper()

	contents := []map[string]interface{}{
		{
			"parts": []map[string]string{
				{"text": prompt},
			},
		},
	}
	return CreateTestRequestBody(t, contents)
}

// NewBufferReader creates a new buffer reader from byte slice
func NewBufferReader(t *testing.T, data []byte) *bytes.Reader {
	t.Helper()

	return bytes.NewReader(data)
}

// RequireNoError is a convenience wrapper for require.NoError
func RequireNoError(t *testing.T, err error) {
	t.Helper()
	require.NoError(t, err)
}

// RequireEqual is a convenience wrapper for require.Equal
func RequireEqual(t *testing.T, expected, actual interface{}) {
	t.Helper()
	require.Equal(t, expected, actual)
}

// AssertEqual is a convenience wrapper for assert.Equal
func AssertEqual(t *testing.T, expected, actual interface{}, msgAndArgs ...interface{}) {
	t.Helper()
	require.Equal(t, expected, actual, msgAndArgs...)
}

// AssertNotEmpty asserts that the given value is not empty
func AssertNotEmpty(t *testing.T, value interface{}, msgAndArgs ...interface{}) {
	t.Helper()
	require.NotEmpty(t, value, msgAndArgs...)
}

// AssertContains asserts that the string contains the substring
func AssertContains(t *testing.T, s, contains string, msgAndArgs ...interface{}) {
	t.Helper()
	require.Contains(t, s, contains, msgAndArgs...)
}

// AssertGreater asserts that the first value is greater than the second
func AssertGreater(t *testing.T, e1, e2 interface{}, msgAndArgs ...interface{}) {
	t.Helper()
	require.Greater(t, e1, e2, msgAndArgs...)
}
