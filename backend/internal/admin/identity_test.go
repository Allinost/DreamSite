package admin_test

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dreamsite/backend/internal/admin"
	"dreamsite/backend/internal/identity"
)

func newIdentityHandler(t *testing.T) *admin.Handler {
	t.Helper()

	service := identity.NewService(identity.NewMemoryStore())

	return admin.NewHandler(nil, service, nil, nil, nil, nil, nil, nil, admin.Config{SiteSlug: "rabbit-house"}, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestAdminIdentityPutAndGet(t *testing.T) {
	handler := newIdentityHandler(t)
	put := admin.RequireToken("test-token")(http.HandlerFunc(handler.PutIdentity))
	request := httptest.NewRequest(
		http.MethodPut,
		"/api/v1/admin/identity",
		strings.NewReader(`{
			"user":{"displayName":"兔兔","note":"面包色兔兔"},
			"character":{"name":"狗狗女王","tagline":"白色毛茸茸"},
			"welcome":{"greeting":"兔兔，你来了。","suggestions":["摸头"]}
		}`),
	)
	request.Header.Set("X-Admin-Token", "test-token")
	recorder := httptest.NewRecorder()

	put.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}

	body := recorder.Body.String()

	for _, expected := range []string{
		`"configured":true`,
		`"displayName":"兔兔"`,
		`"name":"狗狗女王"`,
		`"greeting":"兔兔，你来了。"`,
	} {
		if !strings.Contains(body, expected) {
			t.Fatalf("expected %q in body: %s", expected, body)
		}
	}

	get := admin.RequireToken("test-token")(http.HandlerFunc(handler.GetIdentity))
	getRequest := httptest.NewRequest(http.MethodGet, "/api/v1/admin/identity", nil)
	getRequest.Header.Set("X-Admin-Token", "test-token")
	getRecorder := httptest.NewRecorder()

	get.ServeHTTP(getRecorder, getRequest)

	if getRecorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", getRecorder.Code, getRecorder.Body.String())
	}

	if !bytes.Contains(getRecorder.Body.Bytes(), []byte(`"configured":true`)) {
		t.Fatalf("unexpected get body: %s", getRecorder.Body.String())
	}
}

func TestAdminIdentityDisabled(t *testing.T) {
	handler := admin.NewHandler(nil, nil, nil, nil, nil, nil, nil, nil, admin.Config{SiteSlug: "rabbit-house"}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/identity", nil)
	recorder := httptest.NewRecorder()

	handler.GetIdentity(recorder, request)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", recorder.Code)
	}
}
