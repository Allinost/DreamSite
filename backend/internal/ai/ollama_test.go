package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOllamaEmbedder(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/embed" {
			t.Errorf("unexpected path: %s", r.URL.Path)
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

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"embeddings":[[0.1,0.2],[0.3,0.4]]}`))
	}))
	defer server.Close()

	embedder := NewOllamaEmbedder(OllamaEmbedderConfig{
		BaseURL:   server.URL,
		Model:     "bge-m3",
		Dimension: 2,
	})

	vectors, err := embedder.Embed(context.Background(), []string{"a", "b"})

	if err != nil {
		t.Fatalf("embed: %v", err)
	}

	if len(vectors) != 2 || len(vectors[0]) != 2 || vectors[1][1] != 0.4 {
		t.Fatalf("unexpected vectors: %+v", vectors)
	}
}

func TestOllamaEmbedderDimensionMismatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"embeddings":[[0.1,0.2]]}`))
	}))
	defer server.Close()

	embedder := NewOllamaEmbedder(OllamaEmbedderConfig{
		BaseURL:   server.URL,
		Model:     "bge-m3",
		Dimension: 3,
	})

	_, err := embedder.Embed(context.Background(), []string{"a"})

	if err == nil || !strings.Contains(err.Error(), "dimension") {
		t.Fatalf("expected dimension error, got %v", err)
	}
}

func TestOllamaEmbedderHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "model not found", http.StatusNotFound)
	}))
	defer server.Close()

	embedder := NewOllamaEmbedder(OllamaEmbedderConfig{
		BaseURL: server.URL,
		Model:   "missing",
	})

	_, err := embedder.Embed(context.Background(), []string{"a"})

	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("expected 404 error, got %v", err)
	}
}
