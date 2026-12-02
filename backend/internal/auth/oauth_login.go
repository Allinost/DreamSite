package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"dreamsite/backend/internal/platform"
)

const oauthLoginStateTTL = 10 * time.Minute

type oauthLoginState struct {
	Provider    string
	CallbackURL string
	CreatedAt   time.Time
}

type oauthTokenPayload struct {
	AccessToken      string `json:"access_token"`
	TokenType        string `json:"token_type"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

type oauthUserinfo struct {
	AccountID string
	Email     string
	Name      string
}

// StartOAuthLogin returns the provider authorization URL and remembers a
// short-lived state value. callbackURL must be the exact registered callback.
func (s *Service) StartOAuthLogin(
	ctx context.Context,
	provider string,
	config platform.OAuthConfig,
	callbackURL string,
) (string, error) {
	if config.ClientID == "" || config.ClientSecret == "" {
		return "", fmt.Errorf("OAuth 供应商尚未配置完整")
	}

	state, err := randomToken(24)

	if err != nil {
		return "", err
	}

	now := s.now().UTC()

	s.oauthMu.Lock()
	s.cleanupOAuthStatesLocked(now)
	s.oauthStates[state] = oauthLoginState{
		Provider:    provider,
		CallbackURL: callbackURL,
		CreatedAt:   now,
	}
	s.oauthMu.Unlock()

	authorizeURL, err := url.Parse(config.AuthorizeURL)

	if err != nil {
		return "", fmt.Errorf("invalid OAuth authorize URL: %w", err)
	}

	query := authorizeURL.Query()
	query.Set("response_type", "code")
	query.Set("client_id", config.ClientID)
	query.Set("redirect_uri", callbackURL)
	query.Set("state", state)

	if config.Scopes != "" {
		query.Set("scope", config.Scopes)
	}

	authorizeURL.RawQuery = query.Encode()

	return authorizeURL.String(), nil
}

func (s *Service) CompleteOAuthLogin(
	ctx context.Context,
	provider string,
	config platform.OAuthConfig,
	code string,
	state string,
) (User, []Site, string, error) {
	if strings.TrimSpace(code) == "" || strings.TrimSpace(state) == "" {
		return User{}, nil, "", fmt.Errorf("OAuth 回调缺少 code 或 state")
	}

	s.oauthMu.Lock()
	pending, found := s.oauthStates[state]
	delete(s.oauthStates, state)
	s.oauthMu.Unlock()

	if !found || pending.Provider != provider || s.now().UTC().Sub(pending.CreatedAt) > oauthLoginStateTTL {
		return User{}, nil, "", fmt.Errorf("OAuth state 无效或已过期")
	}

	token, err := s.exchangeOAuthCode(ctx, config, code, pending.CallbackURL)

	if err != nil {
		return User{}, nil, "", err
	}

	info, err := s.fetchOAuthUserinfo(ctx, config, token)

	if err != nil {
		return User{}, nil, "", err
	}

	user, found, err := s.store.FindUserByOAuth(ctx, provider, info.AccountID)

	if err != nil {
		return User{}, nil, "", err
	}

	created := false

	if !found {
		user, _, found, err = s.store.FindUserByEmail(ctx, info.Email)

		if err != nil {
			return User{}, nil, "", err
		}

		if !found {
			user, err = s.store.CreateUser(ctx, info.Email, "", info.Name)

			if err != nil {
				return User{}, nil, "", fmt.Errorf("创建 OAuth 用户失败: %w", err)
			}

			created = true
		}
	}

	if err := s.store.LinkOAuthAccount(ctx, user.ID, provider, info.AccountID); err != nil {
		return User{}, nil, "", err
	}

	if !user.EmailVerified {
		if err := s.store.SetEmailVerified(ctx, user.ID); err != nil {
			return User{}, nil, "", err
		}

		user.EmailVerified = true
	}

	if created {
		if _, err := s.createDefaultSite(ctx, user); err != nil {
			return User{}, nil, "", err
		}
	}

	sites, err := s.store.ListSites(ctx, user.ID)

	if err != nil {
		return User{}, nil, "", err
	}

	sessionToken, err := s.createSession(ctx, user.ID)

	if err != nil {
		return User{}, nil, "", err
	}

	return user, sites, sessionToken, nil
}

func (s *Service) exchangeOAuthCode(
	ctx context.Context,
	config platform.OAuthConfig,
	code string,
	callbackURL string,
) (string, error) {
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {config.ClientID},
		"client_secret": {config.ClientSecret},
		"redirect_uri":  {callbackURL},
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		config.TokenURL,
		strings.NewReader(form.Encode()),
	)

	if err != nil {
		return "", fmt.Errorf("build OAuth token request: %w", err)
	}

	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Accept", "application/json")

	response, err := s.httpClient.Do(request)

	if err != nil {
		return "", fmt.Errorf("request OAuth token: %w", err)
	}

	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))

	if err != nil {
		return "", fmt.Errorf("read OAuth token response: %w", err)
	}

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", fmt.Errorf("OAuth token endpoint returned %d: %s", response.StatusCode, strings.TrimSpace(string(body)))
	}

	var payload oauthTokenPayload

	if err := json.Unmarshal(body, &payload); err != nil {
		return "", fmt.Errorf("decode OAuth token response: %w", err)
	}

	if payload.Error != "" {
		message := payload.ErrorDescription

		if message == "" {
			message = payload.Error
		}

		return "", fmt.Errorf("OAuth token error: %s", message)
	}

	if payload.AccessToken == "" {
		return "", fmt.Errorf("OAuth token response missing access_token")
	}

	return payload.AccessToken, nil
}

func (s *Service) fetchOAuthUserinfo(
	ctx context.Context,
	config platform.OAuthConfig,
	accessToken string,
) (oauthUserinfo, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, config.UserinfoURL, nil)

	if err != nil {
		return oauthUserinfo{}, fmt.Errorf("build OAuth userinfo request: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+accessToken)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "DreamSite")

	response, err := s.httpClient.Do(request)

	if err != nil {
		return oauthUserinfo{}, fmt.Errorf("request OAuth userinfo: %w", err)
	}

	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))

	if err != nil {
		return oauthUserinfo{}, fmt.Errorf("read OAuth userinfo: %w", err)
	}

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return oauthUserinfo{}, fmt.Errorf("OAuth userinfo returned %d: %s", response.StatusCode, strings.TrimSpace(string(body)))
	}

	var payload map[string]any

	if err := json.Unmarshal(body, &payload); err != nil {
		return oauthUserinfo{}, fmt.Errorf("decode OAuth userinfo: %w", err)
	}

	info := oauthUserinfo{
		AccountID: stringValue(payload["sub"]),
		Email:     strings.ToLower(strings.TrimSpace(stringValue(payload["email"]))),
		Name:      strings.TrimSpace(stringValue(payload["name"])),
	}

	if config.Provider == "github" {
		info.AccountID = stringValue(payload["id"])
		info.Email = strings.ToLower(strings.TrimSpace(firstNonEmpty(stringValue(payload["email"]), info.Email)))
		info.Name = strings.TrimSpace(firstNonEmpty(stringValue(payload["name"]), stringValue(payload["login"])))

		if info.Email == "" && config.EmailsURL != "" {
			email, err := s.fetchGitHubEmail(ctx, config.EmailsURL, accessToken)

			if err != nil {
				return oauthUserinfo{}, err
			}

			info.Email = email
		}
	}

	if info.AccountID == "" {
		return oauthUserinfo{}, fmt.Errorf("OAuth userinfo missing account id")
	}

	if info.Email == "" {
		return oauthUserinfo{}, fmt.Errorf("OAuth 账号没有可用邮箱")
	}

	if info.Name == "" {
		info.Name = strings.Split(info.Email, "@")[0]
	}

	return info, nil
}

type githubEmail struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}

func (s *Service) fetchGitHubEmail(ctx context.Context, endpoint string, accessToken string) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)

	if err != nil {
		return "", fmt.Errorf("build GitHub email request: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+accessToken)
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "DreamSite")

	response, err := s.httpClient.Do(request)

	if err != nil {
		return "", fmt.Errorf("request GitHub emails: %w", err)
	}

	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
		return "", fmt.Errorf("GitHub emails returned %d: %s", response.StatusCode, strings.TrimSpace(string(body)))
	}

	var emails []githubEmail

	if err := json.NewDecoder(response.Body).Decode(&emails); err != nil {
		return "", fmt.Errorf("decode GitHub emails: %w", err)
	}

	for _, item := range emails {
		if item.Primary && item.Verified {
			return strings.ToLower(item.Email), nil
		}
	}

	for _, item := range emails {
		if item.Verified {
			return strings.ToLower(item.Email), nil
		}
	}

	return "", fmt.Errorf("GitHub 账号没有已验证邮箱")
}

func (s *Service) cleanupOAuthStatesLocked(now time.Time) {
	for state, pending := range s.oauthStates {
		if now.Sub(pending.CreatedAt) > oauthLoginStateTTL {
			delete(s.oauthStates, state)
		}
	}
}

func stringValue(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case float64:
		return fmt.Sprintf("%.0f", typed)
	case json.Number:
		return typed.String()
	default:
		return ""
	}
}

func firstNonEmpty(value string, fallback string) string {
	if value != "" {
		return value
	}

	return fallback
}
