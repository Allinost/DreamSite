package ai

import (
	"fmt"
	"net/http"
)

type ProviderKind string

const (
	// ProviderNewAPI is the default: an OpenAI-compatible gateway with
	// platform-managed recharge/quota. Users may bind their own New API key.
	ProviderNewAPI ProviderKind = "new-api"
	// ProviderOpenAICompatible covers DeepSeek, Qwen, Moonshot, vLLM, etc.
	ProviderOpenAICompatible ProviderKind = "openai-compatible"
	// ProviderOllama covers local/self-hosted models. Chat uses Ollama's
	// OpenAI-compatible /v1 endpoint; embeddings use /api/embed.
	ProviderOllama ProviderKind = "ollama"
)

const DefaultProviderKind = ProviderNewAPI

type ChatProviderConfig struct {
	Kind       ProviderKind
	BaseURL    string
	APIKey     string
	Model      string
	HTTPClient *http.Client
}

func NewChatProvider(cfg ChatProviderConfig) (ChatProvider, error) {
	kind := cfg.Kind

	if kind == "" {
		kind = DefaultProviderKind
	}

	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("AI provider %q requires a base URL", kind)
	}

	switch kind {
	case ProviderNewAPI, ProviderOpenAICompatible, ProviderOllama:
		return NewOpenAICompatible(OpenAICompatibleConfig{
			Name:       string(kind),
			BaseURL:    cfg.BaseURL,
			APIKey:     cfg.APIKey,
			Model:      cfg.Model,
			HTTPClient: cfg.HTTPClient,
		}), nil
	default:
		return nil, fmt.Errorf("unsupported AI provider %q", kind)
	}
}

type EmbeddingProviderConfig struct {
	Kind       ProviderKind
	BaseURL    string
	APIKey     string
	Model      string
	Dimension  int
	HTTPClient *http.Client
}

func NewEmbeddingProvider(cfg EmbeddingProviderConfig) (EmbeddingProvider, error) {
	kind := cfg.Kind

	if kind == "" {
		kind = ProviderOllama
	}

	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("embedding provider %q requires a base URL", kind)
	}

	switch kind {
	case ProviderOllama:
		return NewOllamaEmbedder(OllamaEmbedderConfig{
			BaseURL:    cfg.BaseURL,
			Model:      cfg.Model,
			Dimension:  cfg.Dimension,
			HTTPClient: cfg.HTTPClient,
		}), nil
	case ProviderNewAPI, ProviderOpenAICompatible:
		return NewOpenAIEmbedder(OpenAIEmbedderConfig{
			BaseURL:    cfg.BaseURL,
			APIKey:     cfg.APIKey,
			Model:      cfg.Model,
			Dimension:  cfg.Dimension,
			HTTPClient: cfg.HTTPClient,
		}), nil
	default:
		return nil, fmt.Errorf("unsupported embedding provider %q", kind)
	}
}
