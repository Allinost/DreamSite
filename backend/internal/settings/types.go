package settings

import (
	"context"
	"time"
)

type Stored struct {
	SiteSlug                   string
	Provider                   string
	BaseURL                    string
	Model                      string
	APIKeyEncrypted            string
	KeyLast4                   string
	KeyFingerprint             string
	QuotaMode                  string
	SystemTokenEncrypted       string
	SystemTokenLast4           string
	NewAPIUserID               string
	AuthType                   string
	OAuthAuthorizeURL          string
	OAuthTokenURL              string
	OAuthClientID              string
	OAuthClientSecretEncrypted string
	OAuthClientSecretLast4     string
	OAuthScopes                string
	OAuthRedirectURL           string
	OAuthAccessTokenEncrypted  string
	OAuthRefreshTokenEncrypted string
	OAuthExpiresAt             time.Time
	OAuthTokenType             string
	OAuthAccountID             string
	UpdatedAt                  time.Time
}

type Public struct {
	SiteSlug               string     `json:"site"`
	Provider               string     `json:"provider"`
	BaseURL                string     `json:"baseUrl"`
	Model                  string     `json:"model"`
	HasAPIKey              bool       `json:"hasApiKey"`
	APIKeyLast4            string     `json:"apiKeyLast4"`
	QuotaMode              string     `json:"quotaMode"`
	HasSystemToken         bool       `json:"hasSystemToken"`
	SystemTokenLast4       string     `json:"systemTokenLast4"`
	NewAPIUserID           string     `json:"newApiUserId"`
	AuthType               string     `json:"authType"`
	OAuthAuthorizeURL      string     `json:"oauthAuthorizeUrl"`
	OAuthTokenURL          string     `json:"oauthTokenUrl"`
	OAuthClientID          string     `json:"oauthClientId"`
	HasOAuthClientSecret   bool       `json:"hasOAuthClientSecret"`
	OAuthClientSecretLast4 string     `json:"oauthClientSecretLast4"`
	OAuthScopes            string     `json:"oauthScopes"`
	OAuthRedirectURL       string     `json:"oauthRedirectUrl"`
	OAuthConnected         bool       `json:"oauthConnected"`
	OAuthAccountID         string     `json:"oauthAccountId"`
	OAuthExpiresAt         *time.Time `json:"oauthExpiresAt,omitempty"`
	UpdatedAt              time.Time  `json:"updatedAt"`
}

type Resolved struct {
	SiteSlug          string
	Provider          string
	BaseURL           string
	Model             string
	APIKey            string
	QuotaMode         string
	SystemToken       string
	NewAPIUserID      string
	AuthType          string
	OAuthAuthorizeURL string
	OAuthTokenURL     string
	OAuthClientID     string
	OAuthClientSecret string
	OAuthScopes       string
	OAuthRedirectURL  string
	OAuthAccessToken  string
	OAuthRefreshToken string
	OAuthExpiresAt    time.Time
	OAuthTokenType    string
	OAuthAccountID    string
	UpdatedAt         time.Time
}

type SaveInput struct {
	Provider               string `json:"provider"`
	BaseURL                string `json:"baseUrl"`
	Model                  string `json:"model"`
	APIKey                 string `json:"apiKey"`
	ClearAPIKey            bool   `json:"clearApiKey"`
	QuotaMode              string `json:"quotaMode"`
	SystemToken            string `json:"systemToken"`
	ClearSystemToken       bool   `json:"clearSystemToken"`
	NewAPIUserID           string `json:"newApiUserId"`
	OAuthAuthorizeURL      string `json:"oauthAuthorizeUrl"`
	OAuthTokenURL          string `json:"oauthTokenUrl"`
	OAuthClientID          string `json:"oauthClientId"`
	OAuthClientSecret      string `json:"oauthClientSecret"`
	ClearOAuthClientSecret bool   `json:"clearOAuthClientSecret"`
	OAuthScopes            string `json:"oauthScopes"`
	OAuthRedirectURL       string `json:"oauthRedirectUrl"`
}

type TestResult struct {
	OK         bool     `json:"ok"`
	StatusCode int      `json:"statusCode"`
	ModelCount int      `json:"modelCount"`
	Models     []string `json:"models"`
}

type Store interface {
	Load(ctx context.Context, siteSlug string) (Stored, bool, error)
	Save(ctx context.Context, siteSlug string, value Stored) error
}
