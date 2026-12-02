package settings_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"dreamsite/backend/internal/secrets"
	"dreamsite/backend/internal/settings"
)

func TestOAuthAuthorizationAndRefresh(t *testing.T) {
	var grantTypes []string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}

		grant := r.Form.Get("grant_type")
		grantTypes = append(grantTypes, grant)

		if r.Form.Get("client_id") != "client-id" || r.Form.Get("client_secret") != "client-secret" {
			t.Errorf("unexpected client credentials: %v", r.Form)
		}

		w.Header().Set("Content-Type", "application/json")

		switch grant {
		case "authorization_code":
			if r.Form.Get("code") != "code-1" {
				t.Errorf("unexpected code: %q", r.Form.Get("code"))
			}

			if r.Form.Get("redirect_uri") != "http://localhost:8080/api/v1/oauth/callback" {
				t.Errorf("unexpected redirect: %q", r.Form.Get("redirect_uri"))
			}

			_, _ = w.Write([]byte(`{"access_token":"access-1","refresh_token":"refresh-1","token_type":"Bearer","expires_in":3600}`))
		case "refresh_token":
			if r.Form.Get("refresh_token") != "refresh-1" {
				t.Errorf("unexpected refresh token: %q", r.Form.Get("refresh_token"))
			}

			_, _ = w.Write([]byte(`{"access_token":"access-2","refresh_token":"refresh-2","token_type":"Bearer","expires_in":3600}`))
		default:
			t.Errorf("unexpected grant type: %q", grant)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()

	cipher, err := secrets.NewCipherFromBytes(bytes.Repeat([]byte("o"), 32))

	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}

	store := settings.NewMemoryStore()
	service := settings.NewService(store, cipher)
	ctx := context.Background()

	public, err := service.Save(ctx, "hikari", settings.SaveInput{
		Provider:          "new-api",
		BaseURL:           "http://NewAPI:3000/v1",
		Model:             "DeepSeek V4.1Flash",
		OAuthAuthorizeURL: server.URL + "/authorize",
		OAuthTokenURL:     server.URL + "/token",
		OAuthClientID:     "client-id",
		OAuthClientSecret: "client-secret",
		OAuthScopes:       "chat",
		OAuthRedirectURL:  "http://localhost:8080/api/v1/oauth/callback",
	})

	if err != nil {
		t.Fatalf("save: %v", err)
	}

	if !public.HasOAuthClientSecret || public.OAuthClientSecretLast4 != "cret" || public.OAuthConnected {
		t.Fatalf("unexpected public settings: %+v", public)
	}

	authorizeURL, err := service.StartOAuth(ctx, "hikari", "")

	if err != nil {
		t.Fatalf("start: %v", err)
	}

	parsed, err := url.Parse(authorizeURL)

	if err != nil {
		t.Fatalf("parse authorize URL: %v", err)
	}

	query := parsed.Query()

	if query.Get("response_type") != "code" ||
		query.Get("client_id") != "client-id" ||
		query.Get("redirect_uri") != "http://localhost:8080/api/v1/oauth/callback" ||
		query.Get("scope") != "chat" ||
		query.Get("state") == "" {
		t.Fatalf("unexpected authorize query: %v", query)
	}

	if err := service.CompleteOAuth(ctx, "hikari", "code-1", query.Get("state")); err != nil {
		t.Fatalf("complete: %v", err)
	}

	resolved, _, err := service.Resolve(ctx, "hikari")

	if err != nil {
		t.Fatalf("resolve: %v", err)
	}

	if resolved.AuthType != "oauth" || resolved.APIKey != "access-1" {
		t.Fatalf("unexpected resolved settings: %+v", resolved)
	}

	stored, _, err := store.Load(ctx, "hikari")

	if err != nil {
		t.Fatalf("load: %v", err)
	}

	stored.OAuthExpiresAt = time.Now().UTC().Add(-time.Hour)

	if err := store.Save(ctx, "hikari", stored); err != nil {
		t.Fatalf("save expired token: %v", err)
	}

	resolved, _, err = service.Resolve(ctx, "hikari")

	if err != nil {
		t.Fatalf("resolve refreshed: %v", err)
	}

	if resolved.APIKey != "access-2" || resolved.OAuthRefreshToken != "refresh-2" {
		t.Fatalf("refresh did not update tokens: %+v", resolved)
	}

	if len(grantTypes) != 2 || grantTypes[0] != "authorization_code" || grantTypes[1] != "refresh_token" {
		t.Fatalf("unexpected token grants: %v", grantTypes)
	}
}

func TestOAuthRejectsUnknownState(t *testing.T) {
	service := newService(t)

	if err := service.CompleteOAuth(context.Background(), "hikari", "code", "missing"); err == nil {
		t.Fatal("expected invalid state error")
	}
}
