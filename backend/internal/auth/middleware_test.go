package auth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"dreamsite/backend/internal/auth"
)

func TestMiddlewareAcceptsSessionAndSiteHeader(t *testing.T) {
	service := newService(t)
	ctx := context.Background()

	token, _, sites, err := service.Register(ctx, "bunny@example.com", "dreamsite123", "兔兔")

	if err != nil {
		t.Fatalf("register: %v", err)
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info, ok := auth.SiteFromContext(r.Context())

		if !ok {
			t.Fatal("site context missing")
		}

		w.Header().Set("X-Test-Site", info.Slug)
		w.Header().Set("X-Test-Role", info.Role)
		w.WriteHeader(http.StatusOK)
	})

	middleware := auth.NewMiddleware(service, "test-admin-token", "fallback-site")
	handler := middleware.RequireSite(next)

	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/ai-settings", nil)
	request.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
	request.Header.Set("X-DS-Site", sites[0].Slug)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}

	if recorder.Header().Get("X-Test-Site") != sites[0].Slug || recorder.Header().Get("X-Test-Role") != "owner" {
		t.Fatalf("unexpected context headers: %v", recorder.Header())
	}

	other := httptest.NewRequest(http.MethodGet, "/api/v1/admin/ai-settings", nil)
	other.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
	other.Header.Set("X-DS-Site", "not-mine")
	otherRecorder := httptest.NewRecorder()
	handler.ServeHTTP(otherRecorder, other)

	if otherRecorder.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for foreign site, got %d", otherRecorder.Code)
	}
}

func TestMiddlewareAcceptsAdminToken(t *testing.T) {
	service := newService(t)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info, _ := auth.SiteFromContext(r.Context())
		w.Header().Set("X-Test-Site", info.Slug)
		w.Header().Set("X-Test-Role", info.Role)
		w.WriteHeader(http.StatusOK)
	})

	handler := auth.NewMiddleware(service, "test-admin-token", "fallback-site").RequireSite(next)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/ai-settings", nil)
	request.Header.Set("X-Admin-Token", "test-admin-token")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	if recorder.Header().Get("X-Test-Site") != "fallback-site" ||
		recorder.Header().Get("X-Test-Role") != "platform_admin" {
		t.Fatalf("unexpected admin context: %v", recorder.Header())
	}
}

func TestMiddlewareRejectsAnonymous(t *testing.T) {
	service := newService(t)
	handler := auth.NewMiddleware(service, "test-admin-token", "fallback-site").
		RequireSite(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))

	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/ai-settings", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", recorder.Code)
	}
}
