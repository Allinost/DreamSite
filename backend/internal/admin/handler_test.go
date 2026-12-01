package admin_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"dreamsite/backend/internal/admin"
	"dreamsite/backend/internal/quota"
	"dreamsite/backend/internal/secrets"
	"dreamsite/backend/internal/settings"
)

func newHandler(t *testing.T) http.Handler {
	t.Helper()

	cipher, err := secrets.NewCipherFromBytes(bytes.Repeat([]byte("k"), 32))

	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}

	service := settings.NewService(settings.NewMemoryStore(), cipher)
	handler := admin.NewHandler(service, nil, nil, nil, nil, "", "", "hikari", slog.New(slog.NewTextHandler(io.Discard, nil)))

	return admin.RequireToken("test-token")(http.HandlerFunc(handler.Get))
}

func TestAdminRequiresToken(t *testing.T) {
	handler := newHandler(t)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/ai-settings", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", recorder.Code)
	}
}

func TestAdminGetWithToken(t *testing.T) {
	handler := newHandler(t)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/ai-settings", nil)
	request.Header.Set("X-Admin-Token", "test-token")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}

	if !strings.Contains(recorder.Body.String(), `"configured":false`) {
		t.Fatalf("unexpected body: %s", recorder.Body.String())
	}
}

func TestAdminPutSettings(t *testing.T) {
	cipher, err := secrets.NewCipherFromBytes(bytes.Repeat([]byte("k"), 32))

	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}

	service := settings.NewService(settings.NewMemoryStore(), cipher)
	handler := admin.NewHandler(service, nil, nil, nil, nil, "", "", "hikari", slog.New(slog.NewTextHandler(io.Discard, nil)))
	router := admin.RequireToken("test-token")(http.HandlerFunc(handler.Put))
	request := httptest.NewRequest(
		http.MethodPut,
		"/api/v1/admin/ai-settings",
		strings.NewReader(`{
			"provider":"new-api",
			"baseUrl":"http://NewAPI:3000/v1",
			"model":"DeepSeek V4.1Flash",
			"apiKey":"sk-test-123456"
		}`),
	)
	request.Header.Set("X-Admin-Token", "test-token")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}

	body := recorder.Body.String()

	for _, expected := range []string{
		`"provider":"new-api"`,
		`"baseUrl":"http://NewAPI:3000/v1"`,
		`"model":"DeepSeek V4.1Flash"`,
		`"hasApiKey":true`,
		`"apiKeyLast4":"3456"`,
	} {
		if !strings.Contains(body, expected) {
			t.Fatalf("expected %q in body: %s", expected, body)
		}
	}

	public, found, err := service.Public(context.Background(), "hikari")

	if err != nil || !found || public.APIKeyLast4 != "3456" {
		t.Fatalf("settings not saved: %+v %v %v", public, found, err)
	}
}

func TestAdminQuotaHistory(t *testing.T) {
	history := quota.NewMemoryHistory()
	ctx := context.Background()
	now := time.Now().UTC()

	for index := 0; index < 3; index++ {
		if err := history.Append(ctx, "hikari", quota.Snapshot{
			Source:    "key",
			Remaining: float64(10 - index),
			Used:      float64(index),
			Currency:  "USD",
			CheckedAt: now.Add(time.Duration(index-2) * time.Hour),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}

	handler := admin.NewHandler(nil, nil, nil, nil, history, "", "", "hikari", slog.New(slog.NewTextHandler(io.Discard, nil)))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/quota/history?days=7", nil)
	recorder := httptest.NewRecorder()

	handler.GetQuotaHistory(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}

	body := recorder.Body.String()

	for _, expected := range []string{
		`"days":7`,
		`"source":"key"`,
		`"remaining":10`,
		`"remaining":8`,
	} {
		if !strings.Contains(body, expected) {
			t.Fatalf("expected %q in body: %s", expected, body)
		}
	}
}

func TestAdminQuotaHistoryClampsDays(t *testing.T) {
	handler := admin.NewHandler(nil, nil, nil, nil, nil, "", "", "hikari", slog.New(slog.NewTextHandler(io.Discard, nil)))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/quota/history?days=999", nil)
	recorder := httptest.NewRecorder()

	handler.GetQuotaHistory(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}

	if !strings.Contains(recorder.Body.String(), `"days":90`) {
		t.Fatalf("days should be clamped: %s", recorder.Body.String())
	}
}
