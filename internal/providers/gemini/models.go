package gemini

// ContentPart represents a part of content (text, image, etc.)
type ContentPart struct {
	Text             string            `json:"text,omitempty"`
	InlineData       *InlineData       `json:"inlineData,omitempty"`
	FunctionCall     *FunctionCall     `json:"functionCall,omitempty"`
	FunctionResponse *FunctionResponse `json:"functionResponse,omitempty"`
}

// InlineData represents inline data (e.g., base64 encoded image)
type InlineData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

// Content represents a message content
type Content struct {
	Role  string        `json:"role"`
	Parts []ContentPart `json:"parts"`
}

// FunctionCall represents a function call
type FunctionCall struct {
	Name string                 `json:"name"`
	Args map[string]interface{} `json:"args"`
}

// FunctionResponse represents a function response
type FunctionResponse struct {
	Name     string                 `json:"name"`
	Response map[string]interface{} `json:"response"`
}

// SafetyRating represents a safety rating
type SafetyRating struct {
	Category    string `json:"category"`
	Probability string `json:"probability"`
}

// Candidate represents a completion candidate
type Candidate struct {
	Content       Content        `json:"content"`
	FinishReason  string         `json:"finishReason,omitempty"`
	Index         int            `json:"index,omitempty"`
	SafetyRatings []SafetyRating `json:"safetyRatings,omitempty"`
}

// UsageMetadata represents token usage metadata
type UsageMetadata struct {
	PromptTokenCount     int `json:"promptTokenCount,omitempty"`
	CandidatesTokenCount int `json:"candidatesTokenCount,omitempty"`
	TotalTokenCount      int `json:"totalTokenCount,omitempty"`
}

// SystemInstruction represents system instruction
type SystemInstruction struct {
	Role  string        `json:"role"`
	Parts []ContentPart `json:"parts"`
}

// GenerationConfig represents generation configuration
type GenerationConfig struct {
	Temperature      float64  `json:"temperature,omitempty"`
	TopK             int      `json:"topK,omitempty"`
	TopP             float64  `json:"topP,omitempty"`
	MaxOutputTokens  int      `json:"maxOutputTokens,omitempty"`
	StopSequences    []string `json:"stopSequences,omitempty"`
	CandidateCount   int      `json:"candidateCount,omitempty"`
	ResponseMimeType string   `json:"responseMimeType,omitempty"`
	ResponseSchema   *Schema  `json:"responseSchema,omitempty"`
}

// Schema represents JSON schema for structured output
type Schema struct {
	Type       string            `json:"type"`
	Properties map[string]Schema `json:"properties,omitempty"`
	Required   []string          `json:"required,omitempty"`
}

// FunctionDeclaration represents a function declaration
type FunctionDeclaration struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// Tool represents a tool (function calling or code execution)
type Tool struct {
	FunctionDeclarations []FunctionDeclaration `json:"functionDeclarations,omitempty"`
	CodeExecution        *CodeExecution        `json:"codeExecution,omitempty"`
}

// CodeExecution represents code execution configuration
type CodeExecution struct {
	Enabled bool `json:"enabled"`
}

// SafetySetting represents a safety setting
type SafetySetting struct {
	Category  string `json:"category"`
	Threshold string `json:"threshold"`
}

// GenerateContentRequest represents a chat completion request
type GenerateContentRequest struct {
	Contents          []Content          `json:"contents"`
	SystemInstruction *SystemInstruction `json:"systemInstruction,omitempty"`
	GenerationConfig  *GenerationConfig  `json:"generationConfig,omitempty"`
	Tools             []Tool             `json:"tools,omitempty"`
	SafetySettings    []SafetySetting    `json:"safetySettings,omitempty"`
}

// GenerateContentResponse represents a chat completion response
type GenerateContentResponse struct {
	Candidates     []Candidate     `json:"candidates"`
	UsageMetadata  *UsageMetadata  `json:"usageMetadata,omitempty"`
	PromptFeedback *PromptFeedback `json:"promptFeedback,omitempty"`
}

// PromptFeedback represents prompt feedback
type PromptFeedback struct {
	BlockReason   string         `json:"blockReason,omitempty"`
	SafetyRatings []SafetyRating `json:"safetyRatings,omitempty"`
}

// StreamChunk represents a streaming response chunk
type StreamChunk struct {
	Candidates []Candidate `json:"candidates"`
}

// ImageGenerationRequest represents an image generation request
type ImageGenerationRequest struct {
	Instances  []ImageInstance  `json:"instances"`
	Parameters *ImageParameters `json:"parameters,omitempty"`
}

// ImageInstance represents a single image generation prompt
type ImageInstance struct {
	Prompt string `json:"prompt"`
}

// ImageParameters represents image generation parameters
type ImageParameters struct {
	SampleCount      int    `json:"sampleCount,omitempty"`
	AspectRatio      string `json:"aspectRatio,omitempty"`
	ImageSize        string `json:"imageSize,omitempty"`
	NegativePrompt   string `json:"negativePrompt,omitempty"`
	Language         string `json:"language,omitempty"`
	Seed             int    `json:"seed,omitempty"`
	PersonGeneration string `json:"personGeneration,omitempty"`
}

// SafetyAttribute represents a safety attribute for generated images
type SafetyAttribute struct {
	Name        string  `json:"name"`
	Score       float64 `json:"score"`
	Description string  `json:"description"`
}

// ImagePrediction represents a generated image prediction
type ImagePrediction struct {
	BytesBase64Encoded string            `json:"bytesBase64Encoded"`
	MimeType           string            `json:"mimeType"`
	SafetyAttributes   []SafetyAttribute `json:"safetyAttributes,omitempty"`
}

// ImageGenerationResponse represents an image generation response
type ImageGenerationResponse struct {
	Predictions []ImagePrediction `json:"predictions"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail represents error details
type ErrorDetail struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Status  string `json:"status"`
}
