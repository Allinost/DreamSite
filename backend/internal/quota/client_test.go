package quota_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"dreamsite/backend/internal/quota"
)

func TestFetchTokenQuota(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/status":
			_, _ = w.Write([]byte(`{"data":{"quota_per_unit":500000,"quota_display_type":"USD"}}`))
		case "/api/usage/token/":
			if r.Header.Get("Authorization") != "Bearer sk-test-key" {
				t.Errorf("unexpected auth: %q", r.Header.Get("Authorization"))
			}
			_, _ = w.Write([]byte(`{"success":true,"data":{
				"total_granted":5000000,
				"total_used":1000000,
				"total_available":4000000,
				"unlimited_quota":false,
				"expires_at":0
			}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := quota.NewClient()
	snapshot, err := client.Fetch(context.Background(), quota.Request{
		BaseURL: server.URL + "/v1",
		APIKey:  "sk-test-key",
	})

	if err != nil {
		t.Fatalf("fetch: %v", err)
	}

	if snapshot.Source != "key" || snapshot.Remaining != 8 || snapshot.Used != 2 || snapshot.Granted != 10 {
		t.Fatalf("unexpected snapshot: %+v", snapshot)
	}

	if snapshot.Currency != "USD" || snapshot.QuotaPerUnit != 500000 {
		t.Fatalf("unexpected unit: %+v", snapshot)
	}
}

func TestFetchAccountQuota(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/status":
			_, _ = w.Write([]byte(`{"data":{"quota_per_unit":500000,"quota_display_type":"USD"}}`))
		case "/api/user/self":
			if r.Header.Get("Authorization") != "Bearer nap-system" {
				t.Errorf("unexpected auth: %q", r.Header.Get("Authorization"))
			}
			if r.Header.Get("New-Api-User") != "42" {
				t.Errorf("unexpected user header: %q", r.Header.Get("New-Api-User"))
			}
			_, _ = w.Write([]byte(`{"success":true,"data":{"quota":3000000,"used_quota":1000000}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := quota.NewClient()
	snapshot, err := client.Fetch(context.Background(), quota.Request{
		BaseURL:     server.URL + "/v1",
		APIKey:      "sk-test-key",
		SystemToken: "nap-system",
		UserID:      "42",
	})

	if err != nil {
		t.Fatalf("fetch: %v", err)
	}

	if snapshot.Source != "account" || snapshot.Remaining != 6 || snapshot.Used != 2 || snapshot.Granted != 8 {
		t.Fatalf("unexpected snapshot: %+v", snapshot)
	}
}

func TestFetchTokenError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/status" {
			_, _ = w.Write([]byte(`{"data":{"quota_per_unit":500000}}`))
			return
		}

		http.Error(w, "invalid token", http.StatusUnauthorized)
	}))
	defer server.Close()

	client := quota.NewClient()
	_, err := client.Fetch(context.Background(), quota.Request{
		BaseURL: server.URL,
		APIKey:  "bad-key",
	})

	if err == nil {
		t.Fatal("expected error")
	}
}
