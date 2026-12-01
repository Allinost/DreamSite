package chat_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dreamsite/backend/internal/ai"
	"dreamsite/backend/internal/chat"
)

type fakeProvider struct{}

func (f *fakeProvider) Name() string {
	return "fake-provider"
}

func (f *fakeProvider) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.Chunk, error) {
	chunks := make(chan ai.Chunk, 3)
	chunks <- ai.Chunk{Text: "你"}
	chunks <- ai.Chunk{Text: "好"}
	chunks <- ai.Chunk{
		Done: true,
		Usage: &ai.Usage{
			PromptTokens:     3,
			CompletionTokens: 2,
			TotalTokens:      5,
		},
	}
	close(chunks)

	return chunks, nil
}

type errorProvider struct{}

func (e *errorProvider) Name() string {
	return "error-provider"
}

func (e *errorProvider) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.Chunk, error) {
	return nil, errors.New("provider unavailable")
}

func newLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestStreamHandlerUsesProvider(t *testing.T) {
	handler := chat.StreamHandler(newLogger(), func(ctx context.Context) (ai.ChatProvider, string, error) {
		return &fakeProvider{}, "DeepSeek V4.1Flash", nil
	})
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/chat/stream",
		strings.NewReader(`{"message":"hi","conversationId":"c1"}`),
	)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	body := recorder.Body.String()

	for _, expected := range []string{
		"event: meta",
		"event: delta",
		"event: done",
		`"text":"你"`,
		`"text":"好"`,
		`"model":"DeepSeek V4.1Flash"`,
		`"provider":"fake-provider"`,
		`"out":2`,
	} {
		if !strings.Contains(body, expected) {
			t.Fatalf("expected %q in response: %s", expected, body)
		}
	}
}

func TestStreamHandlerProviderError(t *testing.T) {
	handler := chat.StreamHandler(newLogger(), func(ctx context.Context) (ai.ChatProvider, string, error) {
		return &errorProvider{}, "DeepSeek V4.1Flash", nil
	})
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/chat/stream",
		strings.NewReader(`{"message":"hi"}`),
	)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	body := recorder.Body.String()

	if !strings.Contains(body, "event: error") || !strings.Contains(body, "PROVIDER_UNAVAILABLE") {
		t.Fatalf("expected provider error event, got: %s", body)
	}
}
