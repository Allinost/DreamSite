package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOpenAIEmbedder(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/embeddings" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("unexpected auth header: %q", r.Header.Get("Authorization"))
		}

		var body struct {
			Model string   `json:"model"`
			Input []string `json:"input"`
		}

		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
			return
		}

		if body.Model != "bge-m3" || len(body.Input) != 2 {
			t.Errorf("unexpected request: %+v", body)
		}

		_, _ = w.Write([]byte(`{"data":[{"embedding":[0.1,0.2]},{"embedding":[0.3,0.4]}]}`))
	}))
	defer server.Close()

	embedder := NewOpenAIEmbedder(OpenAIEmbedderConfig{
		BaseURL:   server.URL + "/v1",
		APIKey:    "test-key",
		Model:     "bge-m3",
		Dimension: 2,
	})

	vectors, err := embedder.Embed(context.Background(), []string{"a", "b"})

	if err != nil {
		t.Fatalf("embed: %v", err)
	}

	if len(vectors) != 2 || vectors[1][1] != 0.4 {
		t.Fatalf("unexpected vectors: %+v", vectors)
	}
}

func TestNewChatProviderDefaultsToNewAPI(t *testing.T) {
	provider, err := NewChatProvider(ChatProviderConfig{
		BaseURL: "https://newapi.example.com/v1",
		Model:   "test-model",
	})

	if err != nil {
		t.Fatalf("new provider: %v", err)
	}

	if provider.Name() != string(ProviderNewAPI) {
		t.Fatalf("expected default provider %q, got %q", ProviderNewAPI, provider.Name())
	}
}

func TestNewChatProviderRequiresBaseURL(t *testing.T) {
	_, err := NewChatProvider(ChatProviderConfig{Model: "test-model"})

	if err == nil || !strings.Contains(err.Error(), "base URL") {
		t.Fatalf("expected base URL error, got %v", err)
	}
}

func TestNewEmbeddingProviderOllama(t *testing.T) {
	provider, err := NewEmbeddingProvider(EmbeddingProviderConfig{
		BaseURL:   "http://localhost:11434",
		Model:     "bge-m3",
		Dimension: 1024,
	})

	if err != nil {
		t.Fatalf("new embedding provider: %v", err)
	}

	if provider.Name() != "ollama" || provider.Dimension() != 1024 {
		t.Fatalf("unexpected provider: %s %d", provider.Name(), provider.Dimension())
	}
}
