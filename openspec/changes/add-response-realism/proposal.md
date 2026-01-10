# Change: Add Response Realism Enhancements

## Why

Current llmock responses feel artificial due to predictable patterns: static response lengths and consistent timing. Real LLM services demonstrate natural variation in both response length and processing delay. This change implements the brainstorming session insights to enhance mock realism through configurable randomization.

## What Changes

- **ADDED** Random response length generation (configurable min/max word count)
- **ADDED** Enhanced delay ranges with configurable min/max TTFT (Time To First Token)
- **MODIFIED** Response generator to support variable length expansion
- **MODIFIED** Configuration structure to include realism settings

## Impact

- **Affected specs:** New capability `response-generation` (no existing specs to modify)
- **Affected code:**
  - `internal/config/config.go` - ResponseConfig struct
  - `internal/responses/generator.go` - GenerateText() and GetTTFT() methods
  - `configs/config.yaml` - New configuration options

## User Value

Users get more realistic mock behavior without code changes:
- Responses vary naturally in length (30-500 words by default)
- Delays vary realistically (50ms-2000ms range)
- Configuration-driven tuning for different testing scenarios
- Backward compatible - new features are opt-in via config

## Testing Impact

- Tests expecting exact response matches may need adjustment
- New tests for random distribution quality
- Performance tests should account for variable timing