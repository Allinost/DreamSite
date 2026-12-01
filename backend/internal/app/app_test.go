package app_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dreamsite/backend/internal/app"
	"dreamsite/backend/internal/config"
)

func newTestHandler() http.Handler {
	cfg := config.Config{
		Env:            "test",
		SiteSlug:       "test-site",
		AllowedOrigins: []string{"http://localhost:5173"},
	}

	return app.New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestHealthz(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recorder := httptest.NewRecorder()

	newTestHandler().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	if !strings.Contains(recorder.Body.String(), "dreamsite-api") {
		t.Fatalf("unexpected body: %s", recorder.Body.String())
	}
}

func TestSiteConfig(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/v1/site", nil)
	recorder := httptest.NewRecorder()

	newTestHandler().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	if !strings.Contains(recorder.Body.String(), "test-site") {
		t.Fatalf("site slug missing from response: %s", recorder.Body.String())
	}
}

func TestChatStream(t *testing.T) {
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/chat/stream",
		strings.NewReader(`{"message":"晚安"}`),
	)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	newTestHandler().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}

	if contentType := recorder.Header().Get("Content-Type"); !strings.Contains(contentType, "text/event-stream") {
		t.Fatalf("expected SSE content type, got %q", contentType)
	}

	body := recorder.Body.String()

	for _, event := range []string{"event: meta", "event: delta", "event: done"} {
		if !strings.Contains(body, event) {
			t.Fatalf("expected %q in stream, got %s", event, body)
		}
	}
}

func TestChatStreamUsesConfiguredProvider(t *testing.T) {
	aiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected AI path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"你\"}}]}\n\n"))
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer aiServer.Close()

	cfg := config.Config{
		Env:            "test",
		SiteSlug:       "test-site",
		AllowedOrigins: []string{"http://localhost:5173"},
		AI: config.AIConfig{
			Provider: "new-api",
			BaseURL:  aiServer.URL + "/v1",
			Model:    "DeepSeek V4.1Flash",
		},
	}
	handler := app.New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/chat/stream",
		strings.NewReader(`{"message":"hi"}`),
	)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	body := recorder.Body.String()

	for _, expected := range []string{
		`"provider":"new-api"`,
		`"model":"DeepSeek V4.1Flash"`,
		`"text":"你"`,
		"event: done",
	} {
		if !strings.Contains(body, expected) {
			t.Fatalf("expected %q in response: %s", expected, body)
		}
	}
}

func TestCORS(t *testing.T) {
	request := httptest.NewRequest(http.MethodOptions, "/api/v1/site", nil)
	request.Header.Set("Origin", "http://localhost:5173")
	recorder := httptest.NewRecorder()

	newTestHandler().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", recorder.Code)
	}

	if origin := recorder.Header().Get("Access-Control-Allow-Origin"); origin != "http://localhost:5173" {
		t.Fatalf("unexpected allow origin: %q", origin)
	}
}
