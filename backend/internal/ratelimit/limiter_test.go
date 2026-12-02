package ratelimit_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"dreamsite/backend/internal/ratelimit"
)

func TestLimiterAllowsWithinWindowAndRejectsBurst(t *testing.T) {
	limiter := ratelimit.New(2, time.Minute)
	handler := limiter.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for index := 0; index < 2; index++ {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		request.RemoteAddr = "127.0.0.1:1234"
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)

		if recorder.Code != http.StatusOK {
			t.Fatalf("request %d should pass, got %d", index, recorder.Code)
		}
	}

	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	request.RemoteAddr = "127.0.0.1:1234"
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", recorder.Code)
	}

	other := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	other.RemoteAddr = "127.0.0.2:1234"
	otherRecorder := httptest.NewRecorder()
	handler.ServeHTTP(otherRecorder, other)

	if otherRecorder.Code != http.StatusOK {
		t.Fatalf("other ip should pass, got %d", otherRecorder.Code)
	}
}
