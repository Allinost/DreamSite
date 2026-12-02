package auth

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	SessionTTL     = 30 * 24 * time.Hour
	MinPasswordLen = 8

	TokenKindVerifyEmail   = "verify_email"
	TokenKindResetPassword = "reset_password"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$`)

type Service struct {
	store       Store
	now         func() time.Time
	httpClient  *http.Client
	oauthMu     sync.Mutex
	oauthStates map[string]oauthLoginState
}

func NewService(store Store) *Service {
	return &Service{
		store:       store,
		now:         time.Now,
		httpClient:  &http.Client{Timeout: 15 * time.Second},
		oauthStates: make(map[string]oauthLoginState),
	}
}

func (s *Service) Register(ctx context.Context, email string, password string, displayName string) (string, User, []Site, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	if !strings.Contains(email, "@") || len(email) < 5 {
		return "", User{}, nil, fmt.Errorf("请输入有效的邮箱地址")
	}

	if len(password) < MinPasswordLen {
		return "", User{}, nil, fmt.Errorf("密码至少需要 %d 位", MinPasswordLen)
	}

	displayName = strings.TrimSpace(displayName)

	if displayName == "" {
		displayName = strings.Split(email, "@")[0]
	}

	passwordHash, err := hashPassword(password)

	if err != nil {
		return "", User{}, nil, err
	}

	user, err := s.store.CreateUser(ctx, email, passwordHash, displayName)

	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") ||
			strings.Contains(strings.ToLower(err.Error()), "already") {
			return "", User{}, nil, fmt.Errorf("这个邮箱已经注册过了")
		}

		return "", User{}, nil, fmt.Errorf("创建账号失败: %w", err)
	}

	site, err := s.createDefaultSite(ctx, user)

	if err != nil {
		return "", User{}, nil, err
	}

	token, err := s.createSession(ctx, user.ID)

	if err != nil {
		return "", User{}, nil, err
	}

	return token, user, []Site{site}, nil
}

func (s *Service) Login(ctx context.Context, email string, password string) (string, User, []Site, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, passwordHash, found, err := s.store.FindUserByEmail(ctx, email)

	if err != nil {
		return "", User{}, nil, err
	}

	if !found || !verifyPassword(passwordHash, password) {
		return "", User{}, nil, fmt.Errorf("邮箱或密码不正确")
	}

	token, err := s.createSession(ctx, user.ID)

	if err != nil {
		return "", User{}, nil, err
	}

	sites, err := s.store.ListSites(ctx, user.ID)

	if err != nil {
		return "", User{}, nil, err
	}

	return token, user, sites, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if strings.TrimSpace(token) == "" {
		return nil
	}

	return s.store.DeleteSession(ctx, tokenHash(token))
}

func (s *Service) Session(ctx context.Context, token string) (User, []Site, bool, error) {
	if strings.TrimSpace(token) == "" {
		return User{}, nil, false, nil
	}

	user, found, err := s.store.FindSession(ctx, tokenHash(token))

	if err != nil || !found {
		return User{}, nil, false, err
	}

	sites, err := s.store.ListSites(ctx, user.ID)

	if err != nil {
		return User{}, nil, false, err
	}

	return user, sites, true, nil
}

func (s *Service) ListSites(ctx context.Context, userID string) ([]Site, error) {
	return s.store.ListSites(ctx, userID)
}

func (s *Service) CreateSite(ctx context.Context, userID string, name string, requestedSlug string) (Site, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		return Site{}, fmt.Errorf("站点名称不能为空")
	}

	slug := strings.ToLower(strings.TrimSpace(requestedSlug))

	if slug == "" {
		slug = slugify(name)

		if slug == "" {
			slug = "my-site"
		}

		slug = slug + "-" + randomSuffix(4)
	}

	if !slugPattern.MatchString(slug) {
		return Site{}, fmt.Errorf("站点地址需要 3–40 位小写字母、数字或连字符")
	}

	site, err := s.store.CreateSite(ctx, userID, slug, name)

	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") ||
			strings.Contains(strings.ToLower(err.Error()), "already") {
			return Site{}, fmt.Errorf("这个站点地址已经被使用了")
		}

		return Site{}, fmt.Errorf("创建站点失败: %w", err)
	}

	return site, nil
}

func (s *Service) SiteRole(ctx context.Context, userID string, slug string) (string, bool, error) {
	return s.store.SiteRole(ctx, userID, slug)
}

func (s *Service) ListMembers(ctx context.Context, siteSlug string) ([]Member, error) {
	return s.store.ListMembers(ctx, siteSlug)
}

func (s *Service) ListInvitations(ctx context.Context, siteSlug string) ([]Invitation, error) {
	return s.store.ListInvitations(ctx, siteSlug)
}

func (s *Service) InviteMember(
	ctx context.Context,
	siteSlug string,
	email string,
	role string,
	invitedBy string,
) (bool, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	if !strings.Contains(email, "@") {
		return false, "", fmt.Errorf("请输入有效的邮箱地址")
	}

	if role != "editor" && role != "viewer" {
		return false, "", fmt.Errorf("成员角色只能是 editor 或 viewer")
	}

	user, _, found, err := s.store.FindUserByEmail(ctx, email)

	if err != nil {
		return false, "", err
	}

	if found {
		roleValue, isMember, err := s.store.SiteRole(ctx, user.ID, siteSlug)

		if err != nil {
			return false, "", err
		}

		if isMember {
			if roleValue == "owner" {
				return false, "", fmt.Errorf("站点所有者已经是成员")
			}

			return false, "", fmt.Errorf("这个用户已经是站点成员")
		}

		if err := s.store.AddMember(ctx, siteSlug, user.ID, role); err != nil {
			return false, "", err
		}

		return true, "", nil
	}

	token, err := randomToken(24)

	if err != nil {
		return false, "", err
	}

	expiresAt := s.now().UTC().Add(7 * 24 * time.Hour)

	if err := s.store.CreateInvitation(
		ctx,
		siteSlug,
		email,
		role,
		tokenHash(token),
		expiresAt,
		invitedBy,
	); err != nil {
		return false, "", err
	}

	return false, token, nil
}

func (s *Service) UpdateMemberRole(ctx context.Context, siteSlug string, userID string, role string) error {
	if role != "editor" && role != "viewer" {
		return fmt.Errorf("成员角色只能是 editor 或 viewer")
	}

	current, found, err := s.store.SiteRole(ctx, userID, siteSlug)

	if err != nil {
		return err
	}

	if !found {
		return fmt.Errorf("成员不存在")
	}

	if current == "owner" {
		return fmt.Errorf("不能修改站点所有者的角色")
	}

	return s.store.UpdateMemberRole(ctx, siteSlug, userID, role)
}

func (s *Service) RemoveMember(ctx context.Context, siteSlug string, userID string) error {
	current, found, err := s.store.SiteRole(ctx, userID, siteSlug)

	if err != nil {
		return err
	}

	if !found {
		return fmt.Errorf("成员不存在")
	}

	if current == "owner" {
		return fmt.Errorf("不能移除站点所有者")
	}

	return s.store.RemoveMember(ctx, siteSlug, userID)
}

func (s *Service) Invitation(ctx context.Context, token string) (Invitation, bool, error) {
	return s.store.FindInvitation(ctx, tokenHash(strings.TrimSpace(token)))
}

func (s *Service) AcceptInvitation(ctx context.Context, token string, userID string) (string, error) {
	return s.store.AcceptInvitation(ctx, tokenHash(strings.TrimSpace(token)), userID)
}

func (s *Service) CreateEmailVerification(ctx context.Context, userID string) (string, error) {
	token, err := randomToken(32)

	if err != nil {
		return "", err
	}

	expiresAt := s.now().UTC().Add(24 * time.Hour)

	if err := s.store.CreateAuthToken(ctx, userID, TokenKindVerifyEmail, tokenHash(token), expiresAt); err != nil {
		return "", err
	}

	return token, nil
}

func (s *Service) VerifyEmail(ctx context.Context, token string) error {
	userID, ok, err := s.store.ConsumeAuthToken(ctx, TokenKindVerifyEmail, tokenHash(strings.TrimSpace(token)))

	if err != nil {
		return err
	}

	if !ok {
		return fmt.Errorf("验证链接无效或已过期")
	}

	return s.store.SetEmailVerified(ctx, userID)
}

func (s *Service) RequestPasswordReset(ctx context.Context, email string) (string, bool, error) {
	user, _, found, err := s.store.FindUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))

	if err != nil {
		return "", false, err
	}

	if !found {
		return "", false, nil
	}

	token, err := randomToken(32)

	if err != nil {
		return "", false, err
	}

	expiresAt := s.now().UTC().Add(30 * time.Minute)

	if err := s.store.CreateAuthToken(ctx, user.ID, TokenKindResetPassword, tokenHash(token), expiresAt); err != nil {
		return "", false, err
	}

	return token, true, nil
}

func (s *Service) ResetPassword(ctx context.Context, token string, password string) error {
	if len(password) < MinPasswordLen {
		return fmt.Errorf("密码至少需要 %d 位", MinPasswordLen)
	}

	userID, ok, err := s.store.ConsumeAuthToken(ctx, TokenKindResetPassword, tokenHash(strings.TrimSpace(token)))

	if err != nil {
		return err
	}

	if !ok {
		return fmt.Errorf("重置链接无效或已过期")
	}

	passwordHash, err := hashPassword(password)

	if err != nil {
		return err
	}

	return s.store.UpdatePassword(ctx, userID, passwordHash)
}

func (s *Service) SeedDemo(ctx context.Context) error {
	const (
		email    = "demo@dreamsite.local"
		password = "dreamsite123"
	)

	user, _, found, err := s.store.FindUserByEmail(ctx, email)

	if err != nil {
		return err
	}

	if !found {
		hash, err := hashPassword(password)

		if err != nil {
			return err
		}

		user, err = s.store.CreateUser(ctx, email, hash, "兔兔")

		if err != nil {
			return err
		}
	}

	for _, spec := range []struct {
		slug string
		name string
	}{
		{slug: "wang-palace-demo", name: "汪汪狗狗屋"},
		{slug: "strawberry-garden", name: "草莓花园"},
	} {
		if _, err := s.store.CreateSite(ctx, user.ID, spec.slug, spec.name); err != nil {
			// Existing sites from an earlier seed are fine.
			continue
		}
	}

	return nil
}

func (s *Service) createDefaultSite(ctx context.Context, user User) (Site, error) {
	base := slugify(user.DisplayName)

	if base == "" {
		base = strings.Split(user.Email, "@")[0]
	}

	if base == "" {
		base = "my-site"
	}

	for attempt := 0; attempt < 4; attempt++ {
		slug := base + "-" + randomSuffix(4)
		site, err := s.store.CreateSite(ctx, user.ID, slug, user.DisplayName+" 的 DreamSite")

		if err == nil {
			return site, nil
		}

		if !strings.Contains(strings.ToLower(err.Error()), "duplicate") &&
			!strings.Contains(strings.ToLower(err.Error()), "already") {
			return Site{}, err
		}
	}

	return Site{}, fmt.Errorf("创建默认站点失败，请稍后重试")
}

func (s *Service) createSession(ctx context.Context, userID string) (string, error) {
	token, err := randomToken(32)

	if err != nil {
		return "", err
	}

	expiresAt := s.now().UTC().Add(SessionTTL)

	if err := s.store.CreateSession(ctx, userID, tokenHash(token), expiresAt); err != nil {
		return "", err
	}

	return token, nil
}

func slugify(value string) string {
	var builder strings.Builder
	lastDash := false

	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			builder.WriteRune(r)
			lastDash = false
		case r == '-' || r == '_' || r == ' ':
			if !lastDash && builder.Len() > 0 {
				builder.WriteByte('-')
				lastDash = true
			}
		}
	}

	return strings.Trim(builder.String(), "-")
}

func randomSuffix(length int) string {
	token, err := randomToken(8)

	if err != nil {
		return "0000"
	}

	token = strings.ToLower(token)
	token = strings.NewReplacer("-", "", "_", "").Replace(token)

	if len(token) > length {
		token = token[:length]
	}

	return token
}
