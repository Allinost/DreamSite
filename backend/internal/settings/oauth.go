package settings

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const oauthStateTTL = 15 * time.Minute

type oauthTokenResponse struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"refresh_token"`
	TokenType        string `json:"token_type"`
	ExpiresIn        int64  `json:"expires_in"`
	Scope            string `json:"scope"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

// StartOAuth builds the provider authorization URL and remembers a short-lived
// state value. The defaultRedirect is used when the site has no redirect
// configured, usually pointing at this API's callback route.
func (s *Service) StartOAuth(ctx context.Context, siteSlug string, defaultRedirect string) (string, error) {
	stored, found, err := s.store.Load(ctx, siteSlug)

	if err != nil {
		return "", err
	}

	if !found {
		return "", fmt.Errorf("还没有保存 AI 供应商配置")
	}

	if strings.TrimSpace(stored.OAuthAuthorizeURL) == "" ||
		strings.TrimSpace(stored.OAuthTokenURL) == "" ||
		strings.TrimSpace(stored.OAuthClientID) == "" {
		return "", fmt.Errorf("OAuth 授权地址、令牌地址和 Client ID 尚未配置")
	}

	redirectURL := strings.TrimSpace(stored.OAuthRedirectURL)

	if redirectURL == "" {
		redirectURL = strings.TrimSpace(defaultRedirect)
	}

	if redirectURL == "" {
		return "", fmt.Errorf("OAuth 回调地址未配置")
	}

	state, err := randomState()

	if err != nil {
		return "", err
	}

	now := s.now().UTC()

	s.oauthMu.Lock()
	s.cleanupOAuthStatesLocked(now)
	s.oauthStates[state] = oauthState{
		SiteSlug:    siteSlug,
		RedirectURL: redirectURL,
		CreatedAt:   now,
	}
	s.oauthMu.Unlock()

	authorizeURL, err := url.Parse(stored.OAuthAuthorizeURL)

	if err != nil {
		return "", fmt.Errorf("invalid OAuth authorize URL: %w", err)
	}

	query := authorizeURL.Query()
	query.Set("response_type", "code")
	query.Set("client_id", stored.OAuthClientID)
	query.Set("redirect_uri", redirectURL)
	query.Set("state", state)

	if strings.TrimSpace(stored.OAuthScopes) != "" {
		query.Set("scope", stored.OAuthScopes)
	}

	authorizeURL.RawQuery = query.Encode()

	return authorizeURL.String(), nil
}

// CompleteOAuth validates the state, exchanges the authorization code, and
// stores the resulting tokens on the site binding.
func (s *Service) CompleteOAuth(ctx context.Context, siteSlug string, code string, state string) error {
	if strings.TrimSpace(code) == "" || strings.TrimSpace(state) == "" {
		return fmt.Errorf("OAuth 回调缺少 code 或 state")
	}

	s.oauthMu.Lock()
	pending, found := s.oauthStates[state]
	delete(s.oauthStates, state)
	s.oauthMu.Unlock()

	if !found {
		return fmt.Errorf("OAuth state 无效或已过期")
	}

	if pending.SiteSlug != siteSlug {
		return fmt.Errorf("OAuth state 与站点不匹配")
	}

	if s.now().UTC().Sub(pending.CreatedAt) > oauthStateTTL {
		return fmt.Errorf("OAuth state 已过期")
	}

	stored, found, err := s.store.Load(ctx, siteSlug)

	if err != nil {
		return err
	}

	if !found {
		return fmt.Errorf("还没有保存 AI 供应商配置")
	}

	clientSecret := ""

	if stored.OAuthClientSecretEncrypted != "" {
		clientSecret, err = s.cipher.Decrypt(stored.OAuthClientSecretEncrypted)

		if err != nil {
			return fmt.Errorf("decrypt OAuth client secret: %w", err)
		}
	}

	form := url.Values{
		"grant_type":   {"authorization_code"},
		"code":         {code},
		"redirect_uri": {pending.RedirectURL},
	}

	token, err := s.requestOAuthToken(ctx, stored, clientSecret, form)

	if err != nil {
		return err
	}

	accessEncrypted, err := s.cipher.Encrypt(token.AccessToken)

	if err != nil {
		return fmt.Errorf("encrypt OAuth access token: %w", err)
	}

	refreshEncrypted := stored.OAuthRefreshTokenEncrypted

	if token.RefreshToken != "" {
		refreshEncrypted, err = s.cipher.Encrypt(token.RefreshToken)

		if err != nil {
			return fmt.Errorf("encrypt OAuth refresh token: %w", err)
		}
	}

	stored.AuthType = "oauth"
	stored.OAuthAccessTokenEncrypted = accessEncrypted
	stored.OAuthRefreshTokenEncrypted = refreshEncrypted
	stored.OAuthExpiresAt = tokenExpiry(s.now().UTC(), token.ExpiresIn)
	stored.OAuthTokenType = defaultTokenType(token.TokenType)
	stored.UpdatedAt = s.now().UTC()

	if token.Scope != "" {
		stored.OAuthScopes = token.Scope
	}

	return s.store.Save(ctx, siteSlug, stored)
}

func (s *Service) refreshOAuthAccessToken(
	ctx context.Context,
	stored *Stored,
	clientSecret string,
	refreshToken string,
	accessToken string,
) (string, string, error) {
	if accessToken != "" &&
		(stored.OAuthExpiresAt.IsZero() || stored.OAuthExpiresAt.After(s.now().UTC().Add(60*time.Second))) {
		return accessToken, refreshToken, nil
	}

	if refreshToken == "" {
		return accessToken, refreshToken, nil
	}

	form := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
	}

	token, err := s.requestOAuthToken(ctx, *stored, clientSecret, form)

	if err != nil {
		return "", "", err
	}

	accessEncrypted, err := s.cipher.Encrypt(token.AccessToken)

	if err != nil {
		return "", "", fmt.Errorf("encrypt refreshed OAuth access token: %w", err)
	}

	refreshEncrypted := stored.OAuthRefreshTokenEncrypted

	if token.RefreshToken != "" {
		refreshEncrypted, err = s.cipher.Encrypt(token.RefreshToken)

		if err != nil {
			return "", "", fmt.Errorf("encrypt refreshed OAuth refresh token: %w", err)
		}

		refreshToken = token.RefreshToken
	}

	stored.AuthType = "oauth"
	stored.OAuthAccessTokenEncrypted = accessEncrypted
	stored.OAuthRefreshTokenEncrypted = refreshEncrypted
	stored.OAuthExpiresAt = tokenExpiry(s.now().UTC(), token.ExpiresIn)
	stored.OAuthTokenType = defaultTokenType(token.TokenType)
	stored.UpdatedAt = s.now().UTC()

	if token.Scope != "" {
		stored.OAuthScopes = token.Scope
	}

	if err := s.store.Save(ctx, stored.SiteSlug, *stored); err != nil {
		return "", "", err
	}

	return token.AccessToken, refreshToken, nil
}

func (s *Service) requestOAuthToken(
	ctx context.Context,
	stored Stored,
	clientSecret string,
	form url.Values,
) (oauthTokenResponse, error) {
	endpoint := strings.TrimSpace(stored.OAuthTokenURL)

	if endpoint == "" {
		return oauthTokenResponse{}, fmt.Errorf("OAuth token URL 未配置")
	}

	form.Set("client_id", stored.OAuthClientID)

	if clientSecret != "" {
		form.Set("client_secret", clientSecret)
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		strings.NewReader(form.Encode()),
	)

	if err != nil {
		return oauthTokenResponse{}, fmt.Errorf("build OAuth token request: %w", err)
	}

	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Accept", "application/json")

	response, err := s.httpClient.Do(request)

	if err != nil {
		return oauthTokenResponse{}, fmt.Errorf("request OAuth token: %w", err)
	}

	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))

	if err != nil {
		return oauthTokenResponse{}, fmt.Errorf("read OAuth token response: %w", err)
	}

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return oauthTokenResponse{}, fmt.Errorf(
			"OAuth token endpoint returned %d: %s",
			response.StatusCode,
			strings.TrimSpace(string(body)),
		)
	}

	var token oauthTokenResponse

	if err := json.Unmarshal(body, &token); err != nil {
		return oauthTokenResponse{}, fmt.Errorf("decode OAuth token response: %w", err)
	}

	if token.Error != "" {
		message := token.ErrorDescription

		if message == "" {
			message = token.Error
		}

		return oauthTokenResponse{}, fmt.Errorf("OAuth token error: %s", message)
	}

	if token.AccessToken == "" {
		return oauthTokenResponse{}, fmt.Errorf("OAuth token response missing access_token")
	}

	return token, nil
}

func (s *Service) cleanupOAuthStatesLocked(now time.Time) {
	for state, pending := range s.oauthStates {
		if now.Sub(pending.CreatedAt) > oauthStateTTL {
			delete(s.oauthStates, state)
		}
	}
}

func randomState() (string, error) {
	buffer := make([]byte, 32)

	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("generate OAuth state: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

func tokenExpiry(now time.Time, expiresIn int64) time.Time {
	if expiresIn <= 0 {
		return time.Time{}
	}

	return now.Add(time.Duration(expiresIn) * time.Second)
}

func defaultTokenType(value string) string {
	if strings.TrimSpace(value) == "" {
		return "Bearer"
	}

	return strings.TrimSpace(value)
}
