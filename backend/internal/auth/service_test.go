package auth_test

import (
	"context"
	"testing"

	"dreamsite/backend/internal/auth"
)

func newService(t *testing.T) *auth.Service {
	t.Helper()

	return auth.NewService(auth.NewMemoryStore())
}

func TestRegisterLoginAndSites(t *testing.T) {
	service := newService(t)
	ctx := context.Background()

	token, user, sites, err := service.Register(ctx, "Bunny@Example.com", "dreamsite123", "兔兔")

	if err != nil {
		t.Fatalf("register: %v", err)
	}

	if token == "" || user.Email != "bunny@example.com" || user.DisplayName != "兔兔" {
		t.Fatalf("unexpected register result: %+v", user)
	}

	if len(sites) != 1 || sites[0].Role != "owner" || sites[0].Slug == "" {
		t.Fatalf("expected one owner site: %+v", sites)
	}

	sessionUser, sessionSites, ok, err := service.Session(ctx, token)

	if err != nil || !ok || sessionUser.ID != user.ID || len(sessionSites) != 1 {
		t.Fatalf("session failed: %+v %+v %v %v", sessionUser, sessionSites, ok, err)
	}

	role, found, err := service.SiteRole(ctx, user.ID, sites[0].Slug)

	if err != nil || !found || role != "owner" {
		t.Fatalf("unexpected role: %q %v %v", role, found, err)
	}

	if _, _, _, err := service.Register(ctx, "bunny@example.com", "dreamsite123", "兔兔"); err == nil {
		t.Fatal("duplicate email should fail")
	}

	if _, _, _, err := service.Login(ctx, "bunny@example.com", "wrong-password"); err == nil {
		t.Fatal("wrong password should fail")
	}

	loginToken, loginUser, loginSites, err := service.Login(ctx, "bunny@example.com", "dreamsite123")

	if err != nil || loginUser.ID != user.ID || len(loginSites) != 1 || loginToken == "" {
		t.Fatalf("login failed: %+v %+v %v", loginUser, loginSites, err)
	}

	if err := service.Logout(ctx, loginToken); err != nil {
		t.Fatalf("logout: %v", err)
	}

	if _, _, ok, _ := service.Session(ctx, loginToken); ok {
		t.Fatal("session should be invalid after logout")
	}
}

func TestCreateSite(t *testing.T) {
	service := newService(t)
	ctx := context.Background()

	_, user, _, err := service.Register(ctx, "bunny@example.com", "dreamsite123", "兔兔")

	if err != nil {
		t.Fatalf("register: %v", err)
	}

	site, err := service.CreateSite(ctx, user.ID, "第二个狗堡", "second-palace")

	if err != nil {
		t.Fatalf("create site: %v", err)
	}

	if site.Slug != "second-palace" || site.Role != "owner" {
		t.Fatalf("unexpected site: %+v", site)
	}

	sites, err := service.ListSites(ctx, user.ID)

	if err != nil || len(sites) != 2 {
		t.Fatalf("expected two sites: %+v %v", sites, err)
	}

	if _, err := service.CreateSite(ctx, user.ID, "重复", "second-palace"); err == nil {
		t.Fatal("duplicate slug should fail")
	}

	if _, err := service.CreateSite(ctx, user.ID, "非法", "A"); err == nil {
		t.Fatal("invalid slug should fail")
	}

	generated, err := service.CreateSite(ctx, user.ID, "自动地址", "")

	if err != nil || generated.Slug == "" {
		t.Fatalf("generated slug failed: %+v %v", generated, err)
	}
}

func TestEmailVerificationAndPasswordReset(t *testing.T) {
	service := newService(t)
	ctx := context.Background()

	_, user, _, err := service.Register(ctx, "bunny@example.com", "dreamsite123", "兔兔")

	if err != nil {
		t.Fatalf("register: %v", err)
	}

	if user.EmailVerified {
		t.Fatal("new user should not be verified")
	}

	token, err := service.CreateEmailVerification(ctx, user.ID)

	if err != nil || token == "" {
		t.Fatalf("create verification: %q %v", token, err)
	}

	if err := service.VerifyEmail(ctx, token); err != nil {
		t.Fatalf("verify: %v", err)
	}

	_, verified, _, err := service.Login(ctx, "bunny@example.com", "dreamsite123")

	if err != nil || !verified.EmailVerified {
		t.Fatalf("user should be verified: %+v %v", verified, err)
	}

	if err := service.VerifyEmail(ctx, token); err == nil {
		t.Fatal("verification token should be single-use")
	}

	resetToken, found, err := service.RequestPasswordReset(ctx, "bunny@example.com")

	if err != nil || !found || resetToken == "" {
		t.Fatalf("request reset: %q %v %v", resetToken, found, err)
	}

	if err := service.ResetPassword(ctx, resetToken, "new-password-123"); err != nil {
		t.Fatalf("reset: %v", err)
	}

	if _, _, _, err := service.Login(ctx, "bunny@example.com", "dreamsite123"); err == nil {
		t.Fatal("old password should fail")
	}

	if _, _, _, err := service.Login(ctx, "bunny@example.com", "new-password-123"); err != nil {
		t.Fatalf("new password should work: %v", err)
	}

	if _, found, err := service.RequestPasswordReset(ctx, "missing@example.com"); err != nil || found {
		t.Fatalf("unknown email should be silent: %v %v", found, err)
	}
}

func TestSeedDemoIsIdempotent(t *testing.T) {
	service := newService(t)
	ctx := context.Background()

	if err := service.SeedDemo(ctx); err != nil {
		t.Fatalf("seed: %v", err)
	}

	if err := service.SeedDemo(ctx); err != nil {
		t.Fatalf("seed again: %v", err)
	}

	_, user, sites, err := service.Login(ctx, "demo@dreamsite.local", "dreamsite123")

	if err != nil {
		t.Fatalf("demo login: %v", err)
	}

	if user.DisplayName != "兔兔" || len(sites) != 2 {
		t.Fatalf("unexpected demo account: %+v %+v", user, sites)
	}
}
