## ADDED Requirements

### Requirement: Random Response Length Generation
The system SHALL generate mock responses with variable word count within a configurable range to simulate natural language variation.

#### Scenario: Random length within configured range
- **WHEN** length variation is enabled and min_words=30, max_words=500
- **THEN** generated responses contain between 30 and 500 words
- **AND** word count follows uniform random distribution across range

#### Scenario: Length variation disabled
- **WHEN** length_variation=false or not configured
- **THEN** responses use base text without expansion
- **AND** behavior matches previous implementation (backward compatible)

#### Scenario: Configurable word count range
- **WHEN** administrator sets min_words=50, max_words=200
- **THEN** all responses fall within 50-200 word range
- **AND** configuration takes effect without code changes

### Requirement: Natural Text Expansion
The system SHALL expand base response text to target word counts using natural-sounding filler phrases and contextual repetition.

#### Scenario: Expansion to target length
- **WHEN** base text has 10 words and target is 100 words
- **THEN** expanded text contains approximately 100 words
- **AND** expansion uses varied filler phrases
- **AND** repeated words appear in natural contexts

#### Scenario: Short base text expansion
- **WHEN** base text is shorter than target word count
- **THEN** system adds filler phrases to reach target
- **AND** maintains grammatical correctness
- **AND** preserves original base text content

#### Scenario: Long base text handling
- **WHEN** base text already exceeds target word count
- **THEN** text is returned unmodified
- **AND** no unnecessary processing occurs

### Requirement: Enhanced Response Delay Range
The system SHALL support configurable minimum and maximum Time To First Token (TTFT) delays to simulate realistic processing variation.

#### Scenario: Delay within configured range
- **WHEN** ttft_min_ms=50, ttft_max_ms=2000
- **THEN** response delays fall between 50ms and 2000ms
- **AND** delays are randomly distributed across range
- **AND** each request gets independent random delay

#### Scenario: Backward compatible single delay
- **WHEN** only ttft_ms=150 is configured (no min/max)
- **THEN** system uses ttft_ms with existing variation logic
- **AND** behavior matches previous implementation
- **AND** no breaking changes to existing configs

#### Scenario: Priority of min/max over single value
- **WHEN** both ttft_ms=150 and ttft_min_ms=50, ttft_max_ms=2000 are set
- **THEN** min/max range takes precedence
- **AND** ttft_ms is ignored for delay calculation
- **AND** variation still applies within range

### Requirement: Configuration-Driven Realism
The system SHALL provide YAML configuration and environment variable overrides for all realism parameters.

#### Scenario: YAML configuration
- **WHEN** administrator edits configs/config.yaml
- **THEN** settings take effect on next restart
- **AND** all parameters are configurable via YAML
- **AND** invalid values are rejected with clear error messages

#### Scenario: Environment variable override
- **WHEN** LLMOCK_RESPONSE_MIN_WORDS=50 is set
- **THEN** environment variable overrides YAML value
- **AND** standard Viper environment mapping applies
- **AND** supports containerized deployments

#### Scenario: Sensible defaults
- **WHEN** no configuration is provided
- **THEN** min_words defaults to 30
- **AND** max_words defaults to 500
- **AND** length_variation defaults to false (opt-in)
- **AND** ttft_min_ms defaults to 50
- **AND** ttft_max_ms defaults to 2000

### Requirement: Backward Compatibility
The system SHALL maintain full backward compatibility with existing configurations and behavior.

#### Scenario: Existing config without new fields
- **WHEN** old config.yaml (pre-change) is used
- **THEN** system operates with previous behavior
- **AND** no errors or warnings occur
- **AND** response length remains static
- **AND** delays use original ttft_ms value

#### Scenario: Gradual migration path
- **WHEN** administrator enables one feature at a time
- **THEN** can enable length_variation without enabling delay ranges
- **AND** can enable delay ranges without length variation
- **AND** features operate independently
- **AND** migration can be incremental

### Requirement: Performance with Randomization
The system SHALL generate realistic variations without significant performance degradation.

#### Scenario: Random generation performance
- **WHEN** generating 1000 responses with randomization enabled
- **THEN** average response time increases by less than 10ms
- **AND** memory usage remains constant
- **AND** no goroutine leaks occur

#### Scenario: Text expansion efficiency
- **WHEN** expanding to 500 words from 10 word base
- **THEN** expansion completes in under 1ms
- **AND** string allocations are minimized
- **AND** no excessive garbage collection pressure
