package platform_test

import (
	"bytes"
	"context"
	"testing"

	"dreamsite/backend/internal/platform"
	"dreamsite/backend/internal/secrets"
)

func newService(t *testing.T) *platform.Service {
	t.Helper()

	cipher, err := secrets.NewCipherFromBytes(bytes.Repeat([]byte("p"), 32))

	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}

	return platform.NewService(platform.NewMemoryStore(), cipher, "http://localhost:8080", "http://localhost:5173")
}

func TestSaveAndLoadPlatformSettings(t *testing.T) {
	service := newService(t)
	ctx := context.Background()

	public, err := service.Save(ctx, platform.SaveInput{
		SMTPHost:                 "smtp.example.com",
		SMTPPort:                 "465",
		SMTPUsername:             "mailer",
		SMTPPassword:             "smtp-secret",
		SMTPFrom:                 "dreamsite@example.com",
		PublicBaseURL:            "https://api.example.com",
		WebBaseURL:               "https://dreamsite.example.com",
		EmailVerificationEnabled: true,
	})

	if err != nil {
		t.Fatalf("save: %v", err)
	}

	if !public.HasSMTPPassword || public.SMTPHost != "smtp.example.com" || public.SMTPPort != "465" {
		t.Fatalf("unexpected public settings: %+v", public)
	}

	if !public.EmailVerificationEnabled || public.WebBaseURL != "https://dreamsite.example.com" {
		t.Fatalf("unexpected public urls: %+v", public)
	}

	smtp, err := service.SMTP(ctx)

	if err != nil || smtp.Password != "smtp-secret" || smtp.From != "dreamsite@example.com" {
		t.Fatalf("unexpected smtp: %+v %v", smtp, err)
	}

	if _, err := service.Save(ctx, platform.SaveInput{
		SMTPHost: "smtp.example.com",
		SMTPFrom: "not-an-email",
	}); err == nil {
		t.Fatal("invalid sender should fail")
	}
}

func TestDefaultsAndMissingSMTP(t *testing.T) {
	service := newService(t)
	ctx := context.Background()

	public, found, err := service.Public(ctx)

	if err != nil || found {
		t.Fatalf("unexpected public: %+v %v %v", public, found, err)
	}

	if public.SMTPPort != "587" || public.PublicBaseURL != "http://localhost:8080" {
		t.Fatalf("unexpected defaults: %+v", public)
	}

	if err := service.SendEmail(ctx, []string{"owner@example.com"}, "test", "body"); err == nil {
		t.Fatal("send without SMTP should fail")
	}
}

func TestOAuthProviderSettings(t *testing.T) {
	service := newService(t)
	ctx := context.Background()

	public, err := service.Save(ctx, platform.SaveInput{
		GitHubEnabled:      true,
		GitHubClientID:     "github-client",
		GitHubClientSecret: "github-secret",
		GoogleEnabled:      true,
		GoogleClientID:     "google-client",
		GoogleClientSecret: "google-secret",
	})

	if err != nil {
		t.Fatalf("save: %v", err)
	}

	if !public.GitHubEnabled || !public.HasGitHubSecret || !public.GoogleEnabled || !public.HasGoogleSecret {
		t.Fatalf("unexpected public settings: %+v", public)
	}

	providers, err := service.EnabledOAuthProviders(ctx)

	if err != nil || len(providers) != 2 {
		t.Fatalf("unexpected providers: %+v %v", providers, err)
	}

	github, found, err := service.OAuthConfig(ctx, "github")

	if err != nil || !found || github.ClientSecret != "github-secret" {
		t.Fatalf("unexpected github config: %+v %v %v", github, found, err)
	}

	if github.AuthorizeURL != "https://github.com/login/oauth/authorize" ||
		github.UserinfoURL != "https://api.github.com/user" {
		t.Fatalf("unexpected github endpoints: %+v", github)
	}

	google, found, err := service.OAuthConfig(ctx, "google")

	if err != nil || !found || google.ClientID != "google-client" || google.ClientSecret != "google-secret" {
		t.Fatalf("unexpected google config: %+v %v %v", google, found, err)
	}
}
