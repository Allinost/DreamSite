package ai

import "context"

// Message is a provider-agnostic chat message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	Name    string `json:"name,omitempty"`
}

type ChatRequest struct {
	Model       string
	Messages    []Message
	Temperature float64
	MaxTokens   int
	TopP        float64
	Stop        []string
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// Chunk is one streamed piece of a chat completion.
type Chunk struct {
	Text  string
	Done  bool
	Usage *Usage
	Err   error
}

type ChatProvider interface {
	Name() string
	Stream(ctx context.Context, req ChatRequest) (<-chan Chunk, error)
}

type EmbeddingProvider interface {
	Name() string
	Dimension() int
	Embed(ctx context.Context, texts []string) ([][]float32, error)
}
