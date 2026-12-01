package settings_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"dreamsite/backend/internal/secrets"
	"dreamsite/backend/internal/settings"
)

func newService(t *testing.T) *settings.Service {
	t.Helper()

	cipher, err := secrets.NewCipherFromBytes(bytes.Repeat([]byte("k"), 32))

	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}

	return settings.NewService(settings.NewMemoryStore(), cipher)
}

func TestSaveAndResolve(t *testing.T) {
	service := newService(t)

	public, err := service.Save(context.Background(), "hikari", settings.SaveInput{
		Provider: "new-api",
		BaseURL:  "http://NewAPI:3000/v1/",
		Model:    "DeepSeek V4.1Flash",
		APIKey:   "sk-test-123456",
	})

	if err != nil {
		t.Fatalf("save: %v", err)
	}

	if public.BaseURL != "http://NewAPI:3000/v1" {
		t.Fatalf("base URL not normalized: %q", public.BaseURL)
	}

	if !public.HasAPIKey || public.APIKeyLast4 != "3456" {
		t.Fatalf("unexpected public settings: %+v", public)
	}

	resolved, found, err := service.Resolve(context.Background(), "hikari")

	if err != nil || !found {
		t.Fatalf("resolve: %v found=%v", err, found)
	}

	if resolved.APIKey != "sk-test-123456" || resolved.Model != "DeepSeek V4.1Flash" {
		t.Fatalf("unexpected resolved settings: %+v", resolved)
	}
}

func TestSaveKeepsAndClearsKey(t *testing.T) {
	service := newService(t)
	ctx := context.Background()

	if _, err := service.Save(ctx, "hikari", settings.SaveInput{
		Provider: "new-api",
		BaseURL:  "http://NewAPI:3000/v1",
		Model:    "DeepSeek V4.1Flash",
		APIKey:   "sk-test-123456",
	}); err != nil {
		t.Fatalf("initial save: %v", err)
	}

	if _, err := service.Save(ctx, "hikari", settings.SaveInput{
		Provider: "new-api",
		BaseURL:  "http://NewAPI:3000/v1",
		Model:    "DeepSeek V4.1Flash",
	}); err != nil {
		t.Fatalf("save without key: %v", err)
	}

	resolved, _, err := service.Resolve(ctx, "hikari")

	if err != nil || resolved.APIKey != "sk-test-123456" {
		t.Fatalf("key should be kept: %v %q", err, resolved.APIKey)
	}

	if _, err := service.Save(ctx, "hikari", settings.SaveInput{
		Provider:    "new-api",
		BaseURL:     "http://NewAPI:3000/v1",
		Model:       "DeepSeek V4.1Flash",
		ClearAPIKey: true,
	}); err != nil {
		t.Fatalf("clear key: %v", err)
	}

	resolved, _, err = service.Resolve(ctx, "hikari")

	if err != nil || resolved.APIKey != "" {
		t.Fatalf("key should be cleared: %v %q", err, resolved.APIKey)
	}
}

func TestQuotaAccountSettings(t *testing.T) {
	service := newService(t)
	ctx := context.Background()

	public, err := service.Save(ctx, "hikari", settings.SaveInput{
		Provider:     "new-api",
		BaseURL:      "http://NewAPI:3000/v1",
		Model:        "DeepSeek V4.1Flash",
		APIKey:       "sk-chat-key",
		QuotaMode:    "account",
		SystemToken:  "nap-system-token",
		NewAPIUserID: "42",
	})

	if err != nil {
		t.Fatalf("save: %v", err)
	}

	if public.QuotaMode != "account" || !public.HasSystemToken || public.SystemTokenLast4 != "oken" {
		t.Fatalf("unexpected public settings: %+v", public)
	}

	resolved, _, err := service.Resolve(ctx, "hikari")

	if err != nil || resolved.SystemToken != "nap-system-token" || resolved.NewAPIUserID != "42" {
		t.Fatalf("unexpected resolved settings: %+v %v", resolved, err)
	}

	if _, err := service.Save(ctx, "hikari", settings.SaveInput{
		Provider:     "new-api",
		BaseURL:      "http://NewAPI:3000/v1",
		Model:        "DeepSeek V4.1Flash",
		QuotaMode:    "key",
		NewAPIUserID: "",
	}); err != nil {
		t.Fatalf("save without system token: %v", err)
	}

	resolved, _, err = service.Resolve(ctx, "hikari")

	if err != nil || resolved.SystemToken != "nap-system-token" {
		t.Fatalf("system token should be kept: %+v %v", resolved, err)
	}

	if _, err := service.Save(ctx, "hikari", settings.SaveInput{
		Provider:         "new-api",
		BaseURL:          "http://NewAPI:3000/v1",
		Model:            "DeepSeek V4.1Flash",
		ClearSystemToken: true,
	}); err != nil {
		t.Fatalf("clear system token: %v", err)
	}

	resolved, _, err = service.Resolve(ctx, "hikari")

	if err != nil || resolved.SystemToken != "" {
		t.Fatalf("system token should be cleared: %+v %v", resolved, err)
	}
}

func TestTestConnection(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/models" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		if r.Header.Get("Authorization") != "Bearer sk-test-123456" {
			t.Errorf("unexpected auth: %q", r.Header.Get("Authorization"))
		}

		_, _ = w.Write([]byte(`{"data":[{"id":"DeepSeek V4.1Flash"},{"id":"other-model"}]}`))
	}))
	defer server.Close()

	service := newService(t)
	result, err := service.Test(context.Background(), "hikari", settings.SaveInput{
		BaseURL: server.URL,
		APIKey:  "sk-test-123456",
	})

	if err != nil {
		t.Fatalf("test: %v", err)
	}

	if !result.OK || result.ModelCount != 2 || result.Models[0] != "DeepSeek V4.1Flash" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestValidation(t *testing.T) {
	service := newService(t)

	if _, err := service.Save(context.Background(), "hikari", settings.SaveInput{
		Provider: "unknown",
		BaseURL:  "http://NewAPI:3000/v1",
		Model:    "model",
	}); err == nil {
		t.Fatal("expected unsupported provider error")
	}

	if _, err := service.Save(context.Background(), "hikari", settings.SaveInput{
		Provider: "new-api",
		BaseURL:  "file:///etc/passwd",
		Model:    "model",
	}); err == nil {
		t.Fatal("expected invalid URL error")
	}

	if _, err := service.Save(context.Background(), "hikari", settings.SaveInput{
		Provider: "new-api",
		BaseURL:  "http://NewAPI:3000/v1",
	}); err == nil {
		t.Fatal("expected empty model error")
	}
}
