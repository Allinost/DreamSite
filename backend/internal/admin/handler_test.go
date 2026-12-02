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
	"dreamsite/backend/internal/auth"
	"dreamsite/backend/internal/notify"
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
	handler := admin.NewHandler(service, nil, nil, nil, nil, nil, nil, nil, admin.Config{SiteSlug: "hikari"}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	return admin.RequireToken("test-token")(http.HandlerFunc(handler.Get))
}

func asPlatformAdmin(r *http.Request) *http.Request {
	return r.WithContext(auth.WithSite(r.Context(), auth.SiteInfo{Role: "platform_admin"}))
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
	handler := admin.NewHandler(service, nil, nil, nil, nil, nil, nil, nil, admin.Config{SiteSlug: "hikari"}, slog.New(slog.NewTextHandler(io.Discard, nil)))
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

	handler := admin.NewHandler(nil, nil, nil, nil, history, nil, nil, nil, admin.Config{SiteSlug: "hikari"}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/quota/history?days=7", nil)
	recorder := httptest.NewRecorder()

	handler.GetQuotaHistory(recorder, asPlatformAdmin(request))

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
	handler := admin.NewHandler(nil, nil, nil, nil, nil, nil, nil, nil, admin.Config{SiteSlug: "hikari"}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/quota/history?days=999", nil)
	recorder := httptest.NewRecorder()

	handler.GetQuotaHistory(recorder, asPlatformAdmin(request))

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}

	if !strings.Contains(recorder.Body.String(), `"days":90`) {
		t.Fatalf("days should be clamped: %s", recorder.Body.String())
	}
}

func TestAdminNotifications(t *testing.T) {
	cipher, err := secrets.NewCipherFromBytes(bytes.Repeat([]byte("k"), 32))

	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}

	notifyService := notify.NewService(
		notify.NewMemoryStore(),
		cipher,
		notify.SMTPConfig{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	handler := admin.NewHandler(nil, nil, nil, nil, nil, notifyService, nil, nil, admin.Config{SiteSlug: "hikari"}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	getRequest := httptest.NewRequest(http.MethodGet, "/api/v1/admin/notifications", nil)
	getRecorder := httptest.NewRecorder()
	handler.GetNotifications(getRecorder, asPlatformAdmin(getRequest))

	if getRecorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", getRecorder.Code, getRecorder.Body.String())
	}

	if !strings.Contains(getRecorder.Body.String(), `"configured":false`) ||
		!strings.Contains(getRecorder.Body.String(), `"lowThreshold":5`) {
		t.Fatalf("unexpected defaults: %s", getRecorder.Body.String())
	}

	putRequest := httptest.NewRequest(
		http.MethodPut,
		"/api/v1/admin/notifications",
		strings.NewReader(`{
			"enabled":true,
			"lowThreshold":4,
			"cooldownMinutes":30,
			"webhookUrl":"https://example.com/hook",
			"webhookFormat":"generic",
			"emailRecipients":["owner@example.com"]
		}`),
	)
	putRecorder := httptest.NewRecorder()
	handler.PutNotifications(putRecorder, asPlatformAdmin(putRequest))

	if putRecorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", putRecorder.Code, putRecorder.Body.String())
	}

	if !strings.Contains(putRecorder.Body.String(), `"hasWebhook":true`) ||
		!strings.Contains(putRecorder.Body.String(), `"configured":true`) {
		t.Fatalf("unexpected saved settings: %s", putRecorder.Body.String())
	}
}
