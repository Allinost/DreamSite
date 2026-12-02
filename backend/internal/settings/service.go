package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"dreamsite/backend/internal/secrets"
)

type oauthState struct {
	SiteSlug    string
	RedirectURL string
	CreatedAt   time.Time
}

type Service struct {
	store       Store
	cipher      *secrets.Cipher
	httpClient  *http.Client
	now         func() time.Time
	oauthMu     sync.Mutex
	oauthStates map[string]oauthState
}

func NewService(store Store, cipher *secrets.Cipher) *Service {
	return &Service{
		store:       store,
		cipher:      cipher,
		httpClient:  &http.Client{Timeout: 15 * time.Second},
		now:         time.Now,
		oauthStates: make(map[string]oauthState),
	}
}

func (s *Service) Public(ctx context.Context, siteSlug string) (Public, bool, error) {
	stored, found, err := s.store.Load(ctx, siteSlug)

	if err != nil || !found {
		return Public{}, found, err
	}

	return Public{
		SiteSlug:               stored.SiteSlug,
		Provider:               stored.Provider,
		BaseURL:                stored.BaseURL,
		Model:                  stored.Model,
		HasAPIKey:              stored.APIKeyEncrypted != "",
		APIKeyLast4:            stored.KeyLast4,
		QuotaMode:              defaultQuotaMode(stored.QuotaMode),
		HasSystemToken:         stored.SystemTokenEncrypted != "",
		SystemTokenLast4:       stored.SystemTokenLast4,
		NewAPIUserID:           stored.NewAPIUserID,
		AuthType:               defaultAuthType(stored.AuthType),
		OAuthAuthorizeURL:      stored.OAuthAuthorizeURL,
		OAuthTokenURL:          stored.OAuthTokenURL,
		OAuthClientID:          stored.OAuthClientID,
		HasOAuthClientSecret:   stored.OAuthClientSecretEncrypted != "",
		OAuthClientSecretLast4: stored.OAuthClientSecretLast4,
		OAuthScopes:            stored.OAuthScopes,
		OAuthRedirectURL:       stored.OAuthRedirectURL,
		OAuthConnected:         stored.OAuthAccessTokenEncrypted != "" || stored.OAuthRefreshTokenEncrypted != "",
		OAuthAccountID:         stored.OAuthAccountID,
		OAuthExpiresAt:         timePointer(stored.OAuthExpiresAt),
		UpdatedAt:              stored.UpdatedAt,
	}, true, nil
}

func (s *Service) Resolve(ctx context.Context, siteSlug string) (Resolved, bool, error) {
	stored, found, err := s.store.Load(ctx, siteSlug)

	if err != nil || !found {
		return Resolved{}, found, err
	}

	apiKey := ""

	if stored.APIKeyEncrypted != "" {
		apiKey, err = s.cipher.Decrypt(stored.APIKeyEncrypted)

		if err != nil {
			return Resolved{}, true, fmt.Errorf("decrypt AI API key: %w", err)
		}
	}

	systemToken := ""

	if stored.SystemTokenEncrypted != "" {
		systemToken, err = s.cipher.Decrypt(stored.SystemTokenEncrypted)

		if err != nil {
			return Resolved{}, true, fmt.Errorf("decrypt New API system token: %w", err)
		}
	}

	oauthClientSecret := ""
	oauthAccessToken := ""
	oauthRefreshToken := ""

	if stored.OAuthClientSecretEncrypted != "" {
		oauthClientSecret, err = s.cipher.Decrypt(stored.OAuthClientSecretEncrypted)

		if err != nil {
			return Resolved{}, true, fmt.Errorf("decrypt OAuth client secret: %w", err)
		}
	}

	if stored.OAuthAccessTokenEncrypted != "" {
		oauthAccessToken, err = s.cipher.Decrypt(stored.OAuthAccessTokenEncrypted)

		if err != nil {
			return Resolved{}, true, fmt.Errorf("decrypt OAuth access token: %w", err)
		}
	}

	if stored.OAuthRefreshTokenEncrypted != "" {
		oauthRefreshToken, err = s.cipher.Decrypt(stored.OAuthRefreshTokenEncrypted)

		if err != nil {
			return Resolved{}, true, fmt.Errorf("decrypt OAuth refresh token: %w", err)
		}
	}

	if defaultAuthType(stored.AuthType) == "oauth" && apiKey == "" {
		refreshed, refreshedToken, err := s.refreshOAuthAccessToken(ctx, &stored, oauthClientSecret, oauthRefreshToken, oauthAccessToken)

		if err != nil {
			return Resolved{}, true, fmt.Errorf("refresh OAuth token: %w", err)
		}

		oauthAccessToken = refreshed
		oauthRefreshToken = refreshedToken
		apiKey = refreshed
	}

	return Resolved{
		SiteSlug:          stored.SiteSlug,
		Provider:          defaultProvider(stored.Provider),
		BaseURL:           stored.BaseURL,
		Model:             stored.Model,
		APIKey:            apiKey,
		QuotaMode:         defaultQuotaMode(stored.QuotaMode),
		SystemToken:       systemToken,
		NewAPIUserID:      stored.NewAPIUserID,
		AuthType:          defaultAuthType(stored.AuthType),
		OAuthAuthorizeURL: stored.OAuthAuthorizeURL,
		OAuthTokenURL:     stored.OAuthTokenURL,
		OAuthClientID:     stored.OAuthClientID,
		OAuthClientSecret: oauthClientSecret,
		OAuthScopes:       stored.OAuthScopes,
		OAuthRedirectURL:  stored.OAuthRedirectURL,
		OAuthAccessToken:  oauthAccessToken,
		OAuthRefreshToken: oauthRefreshToken,
		OAuthExpiresAt:    stored.OAuthExpiresAt,
		OAuthTokenType:    stored.OAuthTokenType,
		OAuthAccountID:    stored.OAuthAccountID,
		UpdatedAt:         stored.UpdatedAt,
	}, true, nil
}

func (s *Service) Save(ctx context.Context, siteSlug string, input SaveInput) (Public, error) {
	if err := validate(input); err != nil {
		return Public{}, err
	}

	existing, found, err := s.store.Load(ctx, siteSlug)

	if err != nil {
		return Public{}, err
	}

	encrypted := ""
	last4 := ""
	fingerprint := ""
	systemTokenEncrypted := ""
	systemTokenLast4 := ""
	oauthAuthorizeURL := ""
	oauthTokenURL := ""
	oauthClientID := ""
	oauthClientSecretEncrypted := ""
	oauthClientSecretLast4 := ""
	oauthScopes := ""
	oauthRedirectURL := ""
	oauthAccessTokenEncrypted := ""
	oauthRefreshTokenEncrypted := ""
	oauthTokenType := "Bearer"
	oauthAccountID := ""
	var oauthExpiresAt time.Time

	if found {
		encrypted = existing.APIKeyEncrypted
		last4 = existing.KeyLast4
		fingerprint = existing.KeyFingerprint
		systemTokenEncrypted = existing.SystemTokenEncrypted
		systemTokenLast4 = existing.SystemTokenLast4
		oauthAuthorizeURL = existing.OAuthAuthorizeURL
		oauthTokenURL = existing.OAuthTokenURL
		oauthClientID = existing.OAuthClientID
		oauthClientSecretEncrypted = existing.OAuthClientSecretEncrypted
		oauthClientSecretLast4 = existing.OAuthClientSecretLast4
		oauthScopes = existing.OAuthScopes
		oauthRedirectURL = existing.OAuthRedirectURL
		oauthAccessTokenEncrypted = existing.OAuthAccessTokenEncrypted
		oauthRefreshTokenEncrypted = existing.OAuthRefreshTokenEncrypted
		oauthTokenType = existing.OAuthTokenType
		oauthAccountID = existing.OAuthAccountID
		oauthExpiresAt = existing.OAuthExpiresAt
	}

	oauthAuthorizeURL = firstNonEmpty(input.OAuthAuthorizeURL, oauthAuthorizeURL)
	oauthTokenURL = firstNonEmpty(input.OAuthTokenURL, oauthTokenURL)
	oauthClientID = firstNonEmpty(input.OAuthClientID, oauthClientID)
	oauthScopes = firstNonEmpty(input.OAuthScopes, oauthScopes)
	oauthRedirectURL = firstNonEmpty(input.OAuthRedirectURL, oauthRedirectURL)

	switch {
	case input.ClearAPIKey:
		encrypted = ""
		last4 = ""
		fingerprint = ""
	case strings.TrimSpace(input.APIKey) != "":
		key := strings.TrimSpace(input.APIKey)
		encrypted, err = s.cipher.Encrypt(key)

		if err != nil {
			return Public{}, fmt.Errorf("encrypt AI API key: %w", err)
		}

		last4 = secrets.Last4(key)
		fingerprint = secrets.Fingerprint(key)
	}

	switch {
	case input.ClearSystemToken:
		systemTokenEncrypted = ""
		systemTokenLast4 = ""
	case strings.TrimSpace(input.SystemToken) != "":
		systemToken := strings.TrimSpace(input.SystemToken)
		systemTokenEncrypted, err = s.cipher.Encrypt(systemToken)

		if err != nil {
			return Public{}, fmt.Errorf("encrypt New API system token: %w", err)
		}

		systemTokenLast4 = secrets.Last4(systemToken)
	}

	switch {
	case input.ClearOAuthClientSecret:
		oauthClientSecretEncrypted = ""
		oauthClientSecretLast4 = ""
	case strings.TrimSpace(input.OAuthClientSecret) != "":
		clientSecret := strings.TrimSpace(input.OAuthClientSecret)
		oauthClientSecretEncrypted, err = s.cipher.Encrypt(clientSecret)

		if err != nil {
			return Public{}, fmt.Errorf("encrypt OAuth client secret: %w", err)
		}

		oauthClientSecretLast4 = secrets.Last4(clientSecret)
	}

	authType := "api_key"

	if encrypted == "" && (oauthAccessTokenEncrypted != "" || oauthRefreshTokenEncrypted != "") {
		authType = "oauth"
	}

	now := s.now().UTC()
	stored := Stored{
		SiteSlug:                   siteSlug,
		Provider:                   defaultProvider(input.Provider),
		BaseURL:                    strings.TrimRight(strings.TrimSpace(input.BaseURL), "/"),
		Model:                      strings.TrimSpace(input.Model),
		APIKeyEncrypted:            encrypted,
		KeyLast4:                   last4,
		KeyFingerprint:             fingerprint,
		QuotaMode:                  defaultQuotaMode(input.QuotaMode),
		SystemTokenEncrypted:       systemTokenEncrypted,
		SystemTokenLast4:           systemTokenLast4,
		NewAPIUserID:               strings.TrimSpace(input.NewAPIUserID),
		AuthType:                   authType,
		OAuthAuthorizeURL:          oauthAuthorizeURL,
		OAuthTokenURL:              oauthTokenURL,
		OAuthClientID:              oauthClientID,
		OAuthClientSecretEncrypted: oauthClientSecretEncrypted,
		OAuthClientSecretLast4:     oauthClientSecretLast4,
		OAuthScopes:                oauthScopes,
		OAuthRedirectURL:           oauthRedirectURL,
		OAuthAccessTokenEncrypted:  oauthAccessTokenEncrypted,
		OAuthRefreshTokenEncrypted: oauthRefreshTokenEncrypted,
		OAuthExpiresAt:             oauthExpiresAt,
		OAuthTokenType:             oauthTokenType,
		OAuthAccountID:             oauthAccountID,
		UpdatedAt:                  now,
	}

	if err := s.store.Save(ctx, siteSlug, stored); err != nil {
		return Public{}, err
	}

	return Public{
		SiteSlug:               siteSlug,
		Provider:               stored.Provider,
		BaseURL:                stored.BaseURL,
		Model:                  stored.Model,
		HasAPIKey:              encrypted != "",
		APIKeyLast4:            last4,
		QuotaMode:              stored.QuotaMode,
		HasSystemToken:         systemTokenEncrypted != "",
		SystemTokenLast4:       systemTokenLast4,
		NewAPIUserID:           stored.NewAPIUserID,
		AuthType:               authType,
		OAuthAuthorizeURL:      oauthAuthorizeURL,
		OAuthTokenURL:          oauthTokenURL,
		OAuthClientID:          oauthClientID,
		HasOAuthClientSecret:   oauthClientSecretEncrypted != "",
		OAuthClientSecretLast4: oauthClientSecretLast4,
		OAuthScopes:            oauthScopes,
		OAuthRedirectURL:       oauthRedirectURL,
		OAuthConnected:         oauthAccessTokenEncrypted != "" || oauthRefreshTokenEncrypted != "",
		OAuthAccountID:         oauthAccountID,
		OAuthExpiresAt:         timePointer(oauthExpiresAt),
		UpdatedAt:              now,
	}, nil
}

func (s *Service) Test(ctx context.Context, siteSlug string, input SaveInput) (TestResult, error) {
	resolved, found, err := s.Resolve(ctx, siteSlug)

	if err != nil {
		return TestResult{}, err
	}

	baseURL := strings.TrimSpace(input.BaseURL)

	if baseURL == "" && found {
		baseURL = resolved.BaseURL
	}

	apiKey := strings.TrimSpace(input.APIKey)

	if apiKey == "" && found {
		apiKey = resolved.APIKey
	}

	if _, err := parseBaseURL(baseURL); err != nil {
		return TestResult{}, err
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		strings.TrimRight(baseURL, "/")+"/models",
		nil,
	)

	if err != nil {
		return TestResult{}, fmt.Errorf("build model list request: %w", err)
	}

	if apiKey != "" {
		request.Header.Set("Authorization", "Bearer "+apiKey)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	response, err := client.Do(request)

	if err != nil {
		return TestResult{}, fmt.Errorf("connect AI provider: %w", err)
	}

	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(response.Body, 2048))

		return TestResult{StatusCode: response.StatusCode}, fmt.Errorf(
			"AI provider returned %d: %s",
			response.StatusCode,
			strings.TrimSpace(string(message)),
		)
	}

	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
		Models []struct {
			ID string `json:"id"`
		} `json:"models"`
	}

	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return TestResult{StatusCode: response.StatusCode}, fmt.Errorf("decode model list: %w", err)
	}

	models := make([]string, 0, len(payload.Data)+len(payload.Models))

	for _, model := range payload.Data {
		if model.ID != "" {
			models = append(models, model.ID)
		}
	}

	for _, model := range payload.Models {
		if model.ID != "" {
			models = append(models, model.ID)
		}
	}

	const maxModels = 20

	if len(models) > maxModels {
		models = models[:maxModels]
	}

	return TestResult{
		OK:         true,
		StatusCode: response.StatusCode,
		ModelCount: len(models),
		Models:     models,
	}, nil
}

func validate(input SaveInput) error {
	provider := defaultProvider(input.Provider)

	switch provider {
	case "new-api", "openai-compatible", "ollama":
	default:
		return fmt.Errorf("unsupported AI provider %q", provider)
	}

	if _, err := parseBaseURL(input.BaseURL); err != nil {
		return err
	}

	if strings.TrimSpace(input.Model) == "" {
		return fmt.Errorf("AI model is required")
	}

	switch defaultQuotaMode(input.QuotaMode) {
	case "key", "account":
	default:
		return fmt.Errorf("unsupported quota mode %q", input.QuotaMode)
	}

	for name, value := range map[string]string{
		"OAuth authorize URL": input.OAuthAuthorizeURL,
		"OAuth token URL":     input.OAuthTokenURL,
		"OAuth redirect URL":  input.OAuthRedirectURL,
	} {
		if strings.TrimSpace(value) == "" {
			continue
		}

		if _, err := parseBaseURL(value); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}

	return nil
}

func defaultAuthType(value string) string {
	if strings.TrimSpace(value) == "oauth" {
		return "oauth"
	}

	return "api_key"
}

func firstNonEmpty(value string, fallback string) string {
	trimmed := strings.TrimSpace(value)

	if trimmed != "" {
		return trimmed
	}

	return fallback
}

func timePointer(value time.Time) *time.Time {
	if value.IsZero() {
		return nil
	}

	utc := value.UTC()

	return &utc
}

func defaultQuotaMode(value string) string {
	mode := strings.TrimSpace(value)

	if mode == "" {
		return "key"
	}

	return mode
}

func parseBaseURL(value string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(value))

	if err != nil {
		return nil, fmt.Errorf("invalid AI base URL: %w", err)
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("AI base URL must use http or https")
	}

	if parsed.Host == "" {
		return nil, fmt.Errorf("AI base URL must include a host")
	}

	return parsed, nil
}

func defaultProvider(value string) string {
	provider := strings.TrimSpace(value)

	if provider == "" {
		return "new-api"
	}

	return provider
}
