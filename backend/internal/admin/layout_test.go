package admin_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dreamsite/backend/internal/admin"
	"dreamsite/backend/internal/layout"
)

func newLayoutHandler(t *testing.T) *admin.Handler {
	t.Helper()

	service := layout.NewService(layout.NewMemoryStore())

	return admin.NewHandler(nil, nil, service, nil, nil, nil, nil, nil, admin.Config{SiteSlug: "rabbit-house"}, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestAdminLayoutPutAndGet(t *testing.T) {
	handler := newLayoutHandler(t)
	put := admin.RequireToken("test-token")(http.HandlerFunc(handler.PutLayout))
	request := httptest.NewRequest(
		http.MethodPut,
		"/api/v1/admin/layout",
		strings.NewReader(`{"tiles":[
			{"id":"chat","size":"lg","order":10,"visible":true},
			{"id":"whack-jio","size":"md","order":20,"visible":false}
		]}`),
	)
	request.Header.Set("X-Admin-Token", "test-token")
	recorder := httptest.NewRecorder()

	put.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}

	if !strings.Contains(recorder.Body.String(), `"configured":true`) ||
		!strings.Contains(recorder.Body.String(), `"id":"whack-jio"`) {
		t.Fatalf("unexpected body: %s", recorder.Body.String())
	}

	get := admin.RequireToken("test-token")(http.HandlerFunc(handler.GetLayout))
	getRequest := httptest.NewRequest(http.MethodGet, "/api/v1/admin/layout", nil)
	getRequest.Header.Set("X-Admin-Token", "test-token")
	getRecorder := httptest.NewRecorder()

	get.ServeHTTP(getRecorder, getRequest)

	if getRecorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", getRecorder.Code, getRecorder.Body.String())
	}

	if !strings.Contains(getRecorder.Body.String(), `"visible":false`) {
		t.Fatalf("unexpected get body: %s", getRecorder.Body.String())
	}
}

func TestAdminLayoutDisabled(t *testing.T) {
	handler := admin.NewHandler(nil, nil, nil, nil, nil, nil, nil, nil, admin.Config{SiteSlug: "rabbit-house"}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/layout", nil)
	recorder := httptest.NewRecorder()

	handler.GetLayout(recorder, request)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", recorder.Code)
	}
}
