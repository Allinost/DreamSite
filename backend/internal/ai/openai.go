package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type OpenAICompatibleConfig struct {
	Name       string
	BaseURL    string
	APIKey     string
	Model      string
	HTTPClient *http.Client
}

type OpenAICompatible struct {
	name       string
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
}

func NewOpenAICompatible(cfg OpenAICompatibleConfig) *OpenAICompatible {
	name := cfg.Name

	if name == "" {
		name = "openai-compatible"
	}

	client := cfg.HTTPClient

	if client == nil {
		// Streaming responses can be long-lived; callers should use context deadlines.
		client = &http.Client{}
	}

	return &OpenAICompatible{
		name:       name,
		baseURL:    cfg.BaseURL,
		apiKey:     cfg.APIKey,
		model:      cfg.Model,
		httpClient: client,
	}
}

func (p *OpenAICompatible) Name() string {
	return p.name
}

func (p *OpenAICompatible) Stream(ctx context.Context, req ChatRequest) (<-chan Chunk, error) {
	model := req.Model

	if model == "" {
		model = p.model
	}

	body := map[string]any{
		"model":    model,
		"messages": req.Messages,
		"stream":   true,
	}

	if req.Temperature > 0 {
		body["temperature"] = req.Temperature
	}

	if req.MaxTokens > 0 {
		body["max_tokens"] = req.MaxTokens
	}

	if req.TopP > 0 {
		body["top_p"] = req.TopP
	}

	if len(req.Stop) > 0 {
		body["stop"] = req.Stop
	}

	payload, err := json.Marshal(body)

	if err != nil {
		return nil, fmt.Errorf("marshal chat request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint(p.baseURL, "/chat/completions"),
		bytes.NewReader(payload),
	)

	if err != nil {
		return nil, fmt.Errorf("build chat request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")

	if p.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)
	}

	resp, err := p.httpClient.Do(httpReq)

	if err != nil {
		return nil, fmt.Errorf("chat request: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

		return nil, fmt.Errorf("chat provider returned %d: %s", resp.StatusCode, strings.TrimSpace(string(message)))
	}

	chunks := make(chan Chunk)

	go func() {
		defer close(chunks)
		defer resp.Body.Close()

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)

		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())

			if line == "" || strings.HasPrefix(line, ":") {
				continue
			}

			if !strings.HasPrefix(line, "data:") {
				continue
			}

			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))

			if data == "[DONE]" {
				send(ctx, chunks, Chunk{Done: true})
				return
			}

			var event struct {
				Choices []struct {
					Delta struct {
						Content string `json:"content"`
					} `json:"delta"`
				} `json:"choices"`
				Usage *Usage `json:"usage"`
			}

			if err := json.Unmarshal([]byte(data), &event); err != nil {
				send(ctx, chunks, Chunk{Err: fmt.Errorf("decode stream event: %w", err)})
				return
			}

			if event.Usage != nil {
				send(ctx, chunks, Chunk{Usage: event.Usage})
			}

			for _, choice := range event.Choices {
				if choice.Delta.Content != "" {
					if !send(ctx, chunks, Chunk{Text: choice.Delta.Content}) {
						return
					}
				}
			}
		}

		if err := scanner.Err(); err != nil {
			send(ctx, chunks, Chunk{Err: fmt.Errorf("read chat stream: %w", err)})
			return
		}

		send(ctx, chunks, Chunk{Done: true})
	}()

	return chunks, nil
}

func endpoint(baseURL, path string) string {
	return strings.TrimRight(baseURL, "/") + "/" + strings.TrimLeft(path, "/")
}

func send(ctx context.Context, chunks chan<- Chunk, chunk Chunk) bool {
	select {
	case chunks <- chunk:
		return true
	case <-ctx.Done():
		return false
	}
}
