# Gemini API Complete Documentation

**Version:** January 2026
**API Base:** `https://generativelanguage.googleapis.com/v1beta`

---

## Table of Contents

1. [Authentication](#authentication)
2. [Models](#models)
3. [Chat Completion API](#chat-completion-api)
4. [Streaming API](#streaming-api)
5. [Image Generation API](#image-generation-api)
6. [Function Calling](#function-calling)
7. [System Instructions](#system-instructions)
8. [Error Handling](#error-handling)
9. [Rate Limits](#rate-limits)
10. [Safety Settings](#safety-settings)

---

## Authentication

### API Key (Recommended)

```http
POST /v1beta/models/gemini-2.5-pro:generateContent
x-goog-api-key: YOUR_API_KEY
Content-Type: application/json
```

### OAuth 2.0 / Service Account

For enterprise applications:

```http
Authorization: Bearer <oauth_token>
```

---

## Models

### Text & Multimodal Models

| Model | Type | Capabilities | Status |
|-------|------|-------------|--------|
| `gemini-3-pro-preview` | Text/Multimodal | Chat, streaming, vision, tools, code execution | Preview |
| `gemini-3-flash-preview` | Text/Multimodal | Chat, streaming, vision, tools | Preview |
| `gemini-2.5-pro` | Text/Multimodal | Chat, streaming, vision, tools, function calling | Stable |
| `gemini-2.5-flash` | Text/Multimodal | Chat, streaming, vision, tools | Stable |
| `gemini-2.5-flash-lite` | Text/Multimodal | Chat, streaming, lightweight | Stable |

### Image Generation Models

| Model | Type | Capabilities | Status |
|-------|------|-------------|--------|
| `gemini-3-pro-image-preview` | Image Generation | Text-to-image, various sizes | Preview |
| `gemini-2.5-flash-image` | Image Generation | Fast text-to-image | Preview |

---

## Chat Completion API

### Endpoint

```
POST /v1beta/models/{model}:generateContent
```

### Request Format

#### Basic Text Request

```json
{
  "contents": [
    {
      "role": "user",
      "parts": [
        {
          "text": "What is the capital of France?"
        }
      ]
    }
  ]
}
```

#### With Generation Config

```json
{
  "contents": [
    {
      "role": "user",
      "parts": [
        {
          "text": "Write a short poem about technology"
        }
      ]
    }
  ],
  "generationConfig": {
    "temperature": 0.7,
    "topK": 40,
    "topP": 0.95,
    "maxOutputTokens": 1024,
    "stopSequences": ["\n\n\n"],
    "candidateCount": 1
  }
}
```

#### With System Instruction

```json
{
  "systemInstruction": {
    "role": "user",
    "parts": [
      {
        "text": "You are a helpful AI assistant. Always respond in a friendly tone."
      }
    ]
  },
  "contents": [
    {
      "role": "user",
      "parts": [
        {
          "text": "Hello!"
        }
      ]
    }
  ]
}
```

#### With Multimodal Input (Image)

```json
{
  "contents": [
    {
      "role": "user",
      "parts": [
        {
          "inline_data": {
            "mime_type": "image/jpeg",
            "data": "base64_encoded_image_data"
          }
        },
        {
          "text": "Describe this image"
        }
      ]
    }
  ]
}
```

#### Multi-turn Conversation

```json
{
  "contents": [
    {
      "role": "user",
      "parts": [
        {
          "text": "What's the weather like?"
        }
      ]
    },
    {
      "role": "model",
      "parts": [
        {
          "text": "I don't have access to real-time weather data. You could check a weather app."
        }
      ]
    },
    {
      "role": "user",
      "parts": [
        {
          "text": "Can you explain why weather changes?"
        }
      ]
    }
  ]
}
```

### Response Format

#### Successful Response

```json
{
  "candidates": [
    {
      "content": {
        "parts": [
          {
            "text": "The capital of France is Paris."
          }
        ],
        "role": "model"
      },
      "finishReason": "STOP",
      "index": 0,
      "safetyRatings": [
        {
          "category": "HARM_CATEGORY_SEXUALLY_EXPLICIT",
          "probability": "NEGLIGIBLE"
        },
        {
          "category": "HARM_CATEGORY_HATE_SPEECH",
          "probability": "NEGLIGIBLE"
        },
        {
          "category": "HARM_CATEGORY_HARASSMENT",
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
    "promptTokenCount": 10,
    "candidatesTokenCount": 8,
    "totalTokenCount": 18
  }
}
```

#### Multiple Candidates

```json
{
  "candidates": [
    {
      "content": {
        "parts": [
          {
            "text": "Response 1"
          }
        ],
        "role": "model"
      },
      "finishReason": "STOP",
      "index": 0
    },
    {
      "content": {
        "parts": [
          {
            "text": "Response 2"
          }
        ],
        "role": "model"
      },
      "finishReason": "STOP",
      "index": 1
    }
  ],
  "usageMetadata": {
    "promptTokenCount": 10,
    "candidatesTokenCount": 25,
    "totalTokenCount": 35
  }
}
```

### Finish Reasons

| Reason | Description |
|--------|-------------|
| `FINISH_REASON_UNSPECIFIED` | Default value |
| `STOP` | Natural stop point |
| `MAX_TOKENS` | Reached max output tokens |
| `SAFETY` | Stopped due to safety settings |
| `RECITATION` | Likely to recite copyrighted content |
| `OTHER` | Other reason |

---

## Streaming API

### Endpoint

```
POST /v1beta/models/{model}:streamGenerateContent?alt=sse
```

### Request Format

Same as non-streaming endpoint.

### Response Format (SSE)

#### SSE Format

Each chunk is sent as a Server-Sent Event with `data:` prefix:

```
data: {"candidates":[{"content":{"parts":[{"text":"The"}]},"index":0}]}

data: {"candidates":[{"content":{"parts":[{"text":" capital"}]},"index":0}]}

data: {"candidates":[{"content":{"parts":[{"text":" of"}]},"index":0}]}

data: {"candidates":[{"content":{"parts":[{"text":" France"}]},"index":0,"finishReason":"STOP"}]}

data: [DONE]
```

#### Chunk Structure

Each SSE chunk contains:

```json
{
  "candidates": [
    {
      "content": {
        "parts": [
          {
            "text": "partial text"
          }
        ],
        "role": "model"
      },
      "index": 0,
      "finishReason": null  // or "STOP" in final chunk
    }
  ]
}
```

### Headers

```http
Content-Type: text/event-stream
Cache-Control: no-cache
Connection: keep-alive
```

---

## Image Generation API

### Endpoint

**Non-streaming:**
```
POST /v1beta/models/{model}:predict
```

**Streaming:**
```
POST /v1beta/models/{model}:streamPredict?alt=sse
```

### Available Models

| Model | Code Name | Purpose | Status |
|-------|-----------|---------|--------|
| `gemini-3-pro-image-preview` | Nano Banana Pro | High quality image generation | Preview |
| `gemini-2.5-flash-image` | Nano Banana | Fast, efficient image generation | Preview |

### Model Capabilities

**gemini-3-pro-image-preview (Nano Banana Pro):**
- Highest image quality
- Fine-grained control
- Advanced style support
- Suitable for professional use

**gemini-2.5-flash-image (Nano Banana):**
- Fast generation speed
- Cost-effective
- Good quality for most use cases
- Lower latency

### Request Format

#### Basic Image Generation

```json
{
  "instances": [
    {
      "prompt": "A beautiful sunset over mountains, digital art style"
    }
  ]
}
```

#### With Advanced Parameters

```json
{
  "instances": [
    {
      "prompt": "A cute robot in a futuristic city"
    }
  ],
  "parameters": {
    "sampleCount": 1,
    "aspectRatio": "1:1",
    "imageSize": "1024x1024",
    "negativePrompt": "blurry, low quality",
    "language": "en",
    "seed": 42,
    "personGeneration": "allowed"
  }
}
```

#### With Multiple Prompts

```json
{
  "instances": [
    {
      "prompt": "A serene mountain landscape at sunrise"
    },
    {
      "prompt": "A futuristic cityscape with flying cars"
    }
  ],
  "parameters": {
    "sampleCount": 1
  }
}
```

### Supported Parameters

| Parameter | Type | Range | Description |
|-----------|------|-------|-------------|
| `sampleCount` | integer | 1-4 | Number of images to generate |
| `aspectRatio` | string | "1:1", "16:9", "9:16", "4:3", "3:4" | Image aspect ratio |
| `imageSize` | string | Various | Specific image dimensions |
| `negativePrompt` | string | - | Things to avoid in image |
| `language` | string | e.g., "en", "es", "fr" | Prompt language code |
| `seed` | integer | - | Random seed for reproducibility |
| `personGeneration` | string | "allowed", "disallowed" | Allow or disallow people in images |

### Aspect Ratio & Size Combinations

| Aspect Ratio | Sample Image Sizes |
|--------------|-------------------|
| 1:1 | 512x512, 1024x1024, 1536x1536 |
| 16:9 | 1024x576, 1920x1080, 2560x1440 |
| 9:16 | 576x1024, 1080x1920, 1440x2560 |
| 4:3 | 1024x768, 1536x1152, 2048x1536 |
| 3:4 | 768x1024, 1152x1536, 1536x2048 |

### Response Format (Non-streaming)

#### Successful Single Image Response

```json
{
  "predictions": [
    {
      "bytesBase64Encoded": "base64_encoded_image_data",
      "mimeType": "image/png",
      "safetyAttributes": [
        {
          "name": "safety_rating",
          "score": 0.01,
          "description": "Safe"
        },
        {
          "name": "person_probability",
          "score": 0.85,
          "description": "Likely contains people"
        }
      ]
    }
  ]
}
```

#### Multiple Images Response

```json
{
  "predictions": [
    {
      "bytesBase64Encoded": "base64_data_image_1",
      "mimeType": "image/png",
      "safetyAttributes": [...]
    },
    {
      "bytesBase64Encoded": "base64_data_image_2",
      "mimeType": "image/png",
      "safetyAttributes": [...]
    },
    {
      "bytesBase64Encoded": "base64_data_image_3",
      "mimeType": "image/png",
      "safetyAttributes": [...]
    }
  ]
}
```

### Response Format (Streaming - SSE)

#### SSE Format

```
data: {"predictions":[{"bytesBase64Encoded":"base64_data","mimeType":"image/png"}]}

data: {"predictions":[{"bytesBase64Encoded":"base64_data","mimeType":"image/png"}]}

data: [DONE]
```

#### Chunk Structure

```json
{
  "predictions": [
    {
      "bytesBase64Encoded": "base64_encoded_image_data",
      "mimeType": "image/png",
      "safetyAttributes": [...]
    }
  ]
}
```

### Streaming Headers

```http
Content-Type: text/event-stream
Cache-Control: no-cache
Connection: keep-alive
```

### Safety Filtering

Image generation includes automatic safety filtering:

```json
{
  "predictions": [
    {
      "bytesBase64Encoded": "...",
      "mimeType": "image/png",
      "safetyAttributes": [
        {
          "name": "adult_content",
          "score": 0.01,
          "description": "Low probability of adult content"
        },
        {
          "name": "violence",
          "score": 0.00,
          "description": "No violence detected"
        },
        {
          "name": "medical",
          "score": 0.02,
          "description": "Low probability of medical content"
        },
        {
          "name": "racy",
          "score": 0.05,
          "description": "Low probability of racy content"
        }
      ]
    }
  ]
}
```

### Error Responses

**Blocked due to safety:**
```json
{
  "error": {
    "code": 400,
    "message": "Image generation blocked due to safety concerns.",
    "status": "INVALID_ARGUMENT"
  }
}
```

**Invalid prompt:**
```json
{
  "error": {
    "code": 400,
    "message": "Invalid prompt: must be at least 10 characters",
    "status": "INVALID_ARGUMENT"
  }
}
```

**Invalid parameters:**
```json
{
  "error": {
    "code": 400,
    "message": "Invalid parameters: sampleCount must be between 1 and 4",
    "status": "INVALID_ARGUMENT"
  }
}
```

### Rate Limits for Image Generation

| Model | Free Tier RPM | Pay-as-you-go RPM |
|-------|--------------|-------------------|
| `gemini-3-pro-image-preview` | 15 | 100 |
| `gemini-2.5-flash-image` | 15 | 150 |

### Best Practices

1. **Use specific seeds** for reproducible results
2. **Provide clear, descriptive prompts** for better quality
3. **Use negative prompts** to avoid unwanted elements
4. **Select appropriate aspect ratio** for your use case
5. **Check safety attributes** in response if content filtering is important

---

## Function Calling

### Request with Function Declaration

```json
{
  "contents": [
    {
      "role": "user",
      "parts": [
        {
          "text": "What's the weather in San Francisco?"
        }
      ]
    }
  ],
  "tools": [
    {
      "functionDeclarations": [
        {
          "name": "get_weather",
          "description": "Get the current weather for a location",
          "parameters": {
            "type": "object",
            "properties": {
              "location": {
                "type": "string",
                "description": "The city and state, e.g. San Francisco, CA"
              }
            },
            "required": ["location"]
          }
        }
      ]
    }
  ]
}
```

### Function Call Response

```json
{
  "candidates": [
    {
      "content": {
        "parts": [
          {
            "functionCall": {
              "name": "get_weather",
              "args": {
                "location": "San Francisco, CA"
              }
            }
          }
        ],
        "role": "model"
      },
      "finishReason": "STOP",
      "index": 0
    }
  ]
}
```

### Function Response (Client to Model)

```json
{
  "contents": [
    {
      "role": "user",
      "parts": [
        {
          "text": "What's the weather in San Francisco?"
        }
      ]
    },
    {
      "role": "model",
      "parts": [
        {
          "functionCall": {
            "name": "get_weather",
            "args": {
              "location": "San Francisco, CA"
            }
          }
        }
      ]
    },
    {
      "role": "function",
      "parts": [
        {
          "functionResponse": {
            "name": "get_weather",
            "response": {
              "temperature": 72,
              "condition": "sunny",
              "humidity": 45
            }
          }
        }
      ]
    }
  ]
}
```

---

## System Instructions

### Set Behavior with System Instruction

```json
{
  "systemInstruction": {
    "role": "user",
    "parts": [
      {
        "text": "You are an expert in software engineering. Provide clear, concise technical advice."
      }
    ]
  },
  "contents": [
    {
      "role": "user",
      "parts": [
        {
          "text": "How should I structure a Go project?"
        }
      ]
    }
  ]
}
```

### Complex System Instruction

```json
{
  "systemInstruction": {
    "role": "user",
    "parts": [
      {
        "text": "You are a helpful AI assistant with the following guidelines:\n\n1. Be concise and direct\n2. Provide code examples when relevant\n3. Acknowledge uncertainty\n4. Suggest follow-up questions\n\nAlways maintain a professional tone."
      }
    ]
  }
}
```

---

## Structured Output (JSON Mode)

### Request with JSON Schema

```json
{
  "contents": [
    {
      "role": "user",
      "parts": [
        {
          "text": "Extract information from: John Doe, 30 years old, Software Engineer"
        }
      ]
    }
  ],
  "generationConfig": {
    "responseMimeType": "application/json",
    "responseSchema": {
      "type": "object",
      "properties": {
        "name": {
          "type": "string"
        },
        "age": {
          "type": "integer"
        },
        "occupation": {
          "type": "string"
        }
      },
      "required": ["name", "age", "occupation"]
    }
  }
}
```

### JSON Response

```json
{
  "candidates": [
    {
      "content": {
        "parts": [
          {
            "text": "{\n  \"name\": \"John Doe\",\n  \"age\": 30,\n  \"occupation\": \"Software Engineer\"\n}"
          }
        ],
        "role": "model"
      },
      "finishReason": "STOP",
      "index": 0
    }
  ]
}
```

---

## Error Handling

### Error Response Format

```json
{
  "error": {
    "code": 400,
    "message": "Invalid request: temperature must be between 0 and 2",
    "status": "INVALID_ARGUMENT"
  }
}
```

### HTTP Error Codes

| Code | Status | Description |
|------|--------|-------------|
| `400` | INVALID_ARGUMENT | Invalid request, bad parameters |
| `401` | UNAUTHENTICATED | Invalid or missing API key |
| `403` | PERMISSION_DENIED | Quota exceeded, insufficient permissions |
| `404` | NOT_FOUND | Model not found |
| `429` | RESOURCE_EXHAUSTED | Rate limit exceeded |
| `500` | INTERNAL | Internal server error |
| `503` | UNAVAILABLE | Service temporarily unavailable |
| `504` | DEADLINE_EXCEEDED | Request timeout |

### Common Error Messages

**Invalid API Key:**
```json
{
  "error": {
    "code": 401,
    "message": "Request had invalid authentication credentials.",
    "status": "UNAUTHENTICATED"
  }
}
```

**Model Not Found:**
```json
{
  "error": {
    "code": 404,
    "message": "Model 'invalid-model' not found.",
    "status": "NOT_FOUND"
  }
}
```

**Rate Limit Exceeded:**
```json
{
  "error": {
    "code": 429,
    "message": "Quota exceeded for API key. Please try again later.",
    "status": "RESOURCE_EXHAUSTED"
  }
}
```

**Invalid Parameter:**
```json
{
  "error": {
    "code": 400,
    "message": "Invalid request: maxOutputTokens must be positive",
    "status": "INVALID_ARGUMENT"
  }
}
```

---

## Rate Limits

### Free Tier

| Model | RPM | TPM | RPD |
|-------|-----|-----|-----|
| `gemini-2.5-flash` | 15 | 1,000,000/month | 1,500/day |
| `gemini-2.5-pro` | 15 | 1,000,000/month | 1,500/day |

### Pay-as-you-go (Tier 1)

| Model | RPM | TPM | RPD |
|-------|-----|-----|-----|
| `gemini-2.5-flash` | 300 | 1,000,000 | 1,500 |
| `gemini-2.5-pro` | 300 | 120,000 | 1,500 |
| `gemini-3-pro-preview` | 300 | 120,000 | 1,500 |

### Rate Limit Dimensions

- **RPM** (Requests Per Minute)
- **TPM** (Tokens Per Minute)
- **RPD** (Requests Per Day)
- **IPM** (Input Tokens Per Minute)

### Rate Limit Headers

```http
X-RateLimit-Limit: 300
X-RateLimit-Remaining: 295
X-RateLimit-Reset: 1234567890
```

---

## Safety Settings

### Request with Safety Configuration

```json
{
  "contents": [
    {
      "role": "user",
      "parts": [
        {
          "text": "Your question here"
        }
      ]
    }
  ],
  "safetySettings": [
    {
      "category": "HARM_CATEGORY_HARASSMENT",
      "threshold": "BLOCK_MEDIUM_AND_ABOVE"
    },
    {
      "category": "HARM_CATEGORY_HATE_SPEECH",
      "threshold": "BLOCK_MEDIUM_AND_ABOVE"
    },
    {
      "category": "HARM_CATEGORY_SEXUALLY_EXPLICIT",
      "threshold": "BLOCK_MEDIUM_AND_ABOVE"
    },
    {
      "category": "HARM_CATEGORY_DANGEROUS_CONTENT",
      "threshold": "BLOCK_MEDIUM_AND_ABOVE"
    }
  ]
}
```

### Safety Categories

| Category | Description |
|----------|-------------|
| `HARM_CATEGORY_HARASSMENT` | Content that promotes harassment |
| `HARM_CATEGORY_HATE_SPEECH` | Content that promotes hate speech |
| `HARM_CATEGORY_SEXUALLY_EXPLICIT` | Sexually explicit content |
| `HARM_CATEGORY_DANGEROUS_CONTENT` | Dangerous or harmful content |

### Threshold Levels

| Threshold | Description |
|-----------|-------------|
| `BLOCK_NONE` | Block nothing |
| `BLOCK_ONLY_HIGH` | Block only high severity |
| `BLOCK_MEDIUM_AND_ABOVE` | Block medium and high severity |
| `BLOCK_LOW_AND_ABOVE` | Block low, medium, and high severity |

### Safety Ratings in Response

```json
{
  "candidates": [
    {
      "content": {
        "parts": [
          {
            "text": "Response text"
          }
        ]
      },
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
  ]
}
```

### Probability Levels

| Level | Description |
|-------|-------------|
| `NEGLIGIBLE` | Negligible probability |
| `LOW` | Low probability |
| `MEDIUM` | Medium probability |
| `HIGH` | High probability |

---

## Generation Config Parameters

### Available Parameters

| Parameter | Type | Range | Description |
|-----------|------|-------|-------------|
| `temperature` | number | 0.0 - 2.0 | Randomness in response generation |
| `topK` | integer | 1 - 100 | Top-k token sampling |
| `topP` | number | 0.0 - 1.0 | Nucleus sampling |
| `maxOutputTokens` | integer | 1 - 8192 | Maximum tokens in response |
| `stopSequences` | array | - | Custom stop sequences |
| `candidateCount` | integer | 1 - 8 | Number of responses to generate |

### Temperature Examples

**Conservative (0.0):**
```json
{
  "generationConfig": {
    "temperature": 0.0
  }
}
```
- More deterministic responses
- Less creative variation

**Balanced (0.7):**
```json
{
  "generationConfig": {
    "temperature": 0.7
  }
}
```
- Good balance of creativity and coherence

**Creative (1.5+):**
```json
{
  "generationConfig": {
    "temperature": 1.8
  }
}
```
- More random and creative responses
- May be less coherent

### Max Tokens Example

```json
{
  "generationConfig": {
    "maxOutputTokens": 512
  }
}
```

### Stop Sequences Example

```json
{
  "generationConfig": {
    "stopSequences": ["\n\n\n", "END"]
  }
}
```

---

## Code Execution

### Request with Code Execution

```json
{
  "contents": [
    {
      "role": "user",
      "parts": [
        {
          "text": "Calculate the sum of numbers 1 to 100 using Python"
        }
      ]
    }
  ],
  "tools": [
    {
      "codeExecution": {
        "enabled": true
      }
    }
  ]
}
```

### Code Execution Response

```json
{
  "candidates": [
    {
      "content": {
        "parts": [
          {
            "text": "I'll calculate that for you using Python."
          },
          {
            "executableCode": {
              "language": "PYTHON",
              "code": "print(sum(range(1, 101)))"
            }
          },
          {
            "codeExecutionResult": {
              "output": "5050"
            }
          },
          {
            "text": "\n\nThe sum of numbers from 1 to 100 is 5050."
          }
        ]
      }
    }
  ]
}
```

---

## Context Caching

### Enable Context Caching

```json
{
  "contents": [
    {
      "role": "user",
      "parts": [
        {
          "text": "Long context that should be cached..."
        }
      ]
    }
  ],
  "cachedContent": {
    "role": "user",
    "parts": [
      {
        "text": "Cached context content"
      }
    ],
    "ttl": "3600s"
  }
}
```

### Response with Cache Token

```json
{
  "cachedContent": {
    "name": "cachedContents/1234567890",
    "createTime": "2026-01-08T10:00:00.000Z",
    "updateTime": "2026-01-08T10:00:00.000Z",
    "expireTime": "2026-01-08T11:00:00.000Z"
  }
}
```

---

## Versioning

### API Versioning

- Current stable API: `v1beta`
- Endpoint path: `/v1beta/models/...`
- Model versioning: `gemini-2.5-pro`, `gemini-3-pro-preview`

### Backward Compatibility

- `v1beta` APIs may have breaking changes
- Use specific model versions for stability
- Monitor changelog for updates

---

## Best Practices

### 1. Error Handling

Always check for errors in responses:

```json
{
  "error": {
    "code": 429,
    "message": "Rate limit exceeded"
  }
}
```

### 2. Streaming

Use streaming for long responses:

```
POST /v1beta/models/gemini-2.5-pro:streamGenerateContent?alt=sse
```

### 3. Rate Limits

Implement exponential backoff:

```javascript
async function withBackoff(fn, maxRetries = 3) {
  for (let i = 0; i < maxRetries; i++) {
    try {
      return await fn();
    } catch (error) {
      if (error.status === 429 && i < maxRetries - 1) {
        const delay = Math.pow(2, i) * 1000;
        await new Promise(resolve => setTimeout(resolve, delay));
      } else {
        throw error;
      }
    }
  }
}
```

### 4. Safety Settings

Use appropriate safety thresholds:

```json
{
  "safetySettings": [
    {
      "category": "HARM_CATEGORY_HARASSMENT",
      "threshold": "BLOCK_MEDIUM_AND_ABOVE"
    }
  ]
}
```

### 5. Token Usage

Monitor token usage in response:

```json
{
  "usageMetadata": {
    "promptTokenCount": 100,
    "candidatesTokenCount": 200,
    "totalTokenCount": 300
  }
}
```

---

## Reference

- Official Documentation: https://ai.google.dev
- API Reference: https://ai.google.dev/api
- Models: https://ai.google.dev/models
- Pricing: https://ai.google.dev/pricing
