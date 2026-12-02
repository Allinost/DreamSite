package auth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"dreamsite/backend/internal/platform"
)

func TestOAuthLoginCreatesAndReusesUser(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			_ = r.ParseForm()

			if r.Form.Get("client_id") != "client-id" || r.Form.Get("client_secret") != "client-secret" {
				t.Errorf("unexpected client credentials: %v", r.Form)
			}

			w.Header().Set("content-type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"access-token","token_type":"Bearer"}`))
		case "/user":
			if r.Header.Get("Authorization") != "Bearer access-token" {
				t.Errorf("unexpected auth header: %q", r.Header.Get("Authorization"))
			}

			w.Header().Set("content-type", "application/json")
			_, _ = w.Write([]byte(`{"id":12345,"login":"bunny","name":"兔兔","email":"bunny@example.com"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	service := newService(t)
	ctx := context.Background()
	config := platform.OAuthConfig{
		Provider:     "github",
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		AuthorizeURL: server.URL + "/authorize",
		TokenURL:     server.URL + "/token",
		UserinfoURL:  server.URL + "/user",
		Scopes:       "read:user user:email",
	}
	callbackURL := "http://localhost:8080/api/v1/auth/oauth/github/callback"

	authorizeURL, err := service.StartOAuthLogin(ctx, "github", config, callbackURL)

	if err != nil {
		t.Fatalf("start: %v", err)
	}

	parsed, err := url.Parse(authorizeURL)

	if err != nil {
		t.Fatalf("parse authorize URL: %v", err)
	}

	query := parsed.Query()

	if query.Get("client_id") != "client-id" ||
		query.Get("redirect_uri") != callbackURL ||
		query.Get("scope") != "read:user user:email" ||
		query.Get("state") == "" {
		t.Fatalf("unexpected authorize query: %v", query)
	}

	user, sites, sessionToken, err := service.CompleteOAuthLogin(
		ctx,
		"github",
		config,
		"code-1",
		query.Get("state"),
	)

	if err != nil {
		t.Fatalf("complete: %v", err)
	}

	if user.Email != "bunny@example.com" || !user.EmailVerified || len(sites) != 1 {
		t.Fatalf("unexpected user: %+v sites=%+v", user, sites)
	}

	if _, _, ok, err := service.Session(ctx, sessionToken); err != nil || !ok {
		t.Fatalf("session should be valid: %v %v", ok, err)
	}

	authorizeURL, err = service.StartOAuthLogin(ctx, "github", config, callbackURL)

	if err != nil {
		t.Fatalf("start again: %v", err)
	}

	parsed, _ = url.Parse(authorizeURL)
	again, againSites, _, err := service.CompleteOAuthLogin(
		ctx,
		"github",
		config,
		"code-2",
		parsed.Query().Get("state"),
	)

	if err != nil {
		t.Fatalf("complete again: %v", err)
	}

	if again.ID != user.ID || len(againSites) != 1 {
		t.Fatalf("OAuth login should reuse user: %+v %+v", again, againSites)
	}
}

func TestOAuthLoginRejectsUnknownState(t *testing.T) {
	service := newService(t)

	_, _, _, err := service.CompleteOAuthLogin(
		context.Background(),
		"github",
		platform.OAuthConfig{Provider: "github", TokenURL: "http://localhost", UserinfoURL: "http://localhost"},
		"code",
		"missing",
	)

	if err == nil {
		t.Fatal("expected invalid state error")
	}
}
