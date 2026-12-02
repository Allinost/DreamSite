package platform

import (
	"context"
	"time"
)

type Stored struct {
	SMTPHost                    string
	SMTPPort                    string
	SMTPUsername                string
	SMTPPasswordEncrypted       string
	SMTPFrom                    string
	PublicBaseURL               string
	WebBaseURL                  string
	EmailVerificationEnabled    bool
	GitHubEnabled               bool
	GitHubClientID              string
	GitHubClientSecretEncrypted string
	GoogleEnabled               bool
	GoogleClientID              string
	GoogleClientSecretEncrypted string
	AuthRateLimit               int
	AuthRateWindowSeconds       int
	UpdatedAt                   time.Time
}

type Public struct {
	SMTPHost                 string    `json:"smtpHost"`
	SMTPPort                 string    `json:"smtpPort"`
	SMTPUsername             string    `json:"smtpUsername"`
	HasSMTPPassword          bool      `json:"hasSmtpPassword"`
	SMTPFrom                 string    `json:"smtpFrom"`
	PublicBaseURL            string    `json:"publicBaseUrl"`
	WebBaseURL               string    `json:"webBaseUrl"`
	EmailVerificationEnabled bool      `json:"emailVerificationEnabled"`
	GitHubEnabled            bool      `json:"githubEnabled"`
	GitHubClientID           string    `json:"githubClientId"`
	HasGitHubSecret          bool      `json:"hasGithubSecret"`
	GoogleEnabled            bool      `json:"googleEnabled"`
	GoogleClientID           string    `json:"googleClientId"`
	HasGoogleSecret          bool      `json:"hasGoogleSecret"`
	AuthRateLimit            int       `json:"authRateLimit"`
	AuthRateWindowSeconds    int       `json:"authRateWindowSeconds"`
	UpdatedAt                time.Time `json:"updatedAt"`
}

type SaveInput struct {
	SMTPHost                 string `json:"smtpHost"`
	SMTPPort                 string `json:"smtpPort"`
	SMTPUsername             string `json:"smtpUsername"`
	SMTPPassword             string `json:"smtpPassword"`
	ClearSMTPPassword        bool   `json:"clearSmtpPassword"`
	SMTPFrom                 string `json:"smtpFrom"`
	PublicBaseURL            string `json:"publicBaseUrl"`
	WebBaseURL               string `json:"webBaseUrl"`
	EmailVerificationEnabled bool   `json:"emailVerificationEnabled"`
	GitHubEnabled            bool   `json:"githubEnabled"`
	GitHubClientID           string `json:"githubClientId"`
	GitHubClientSecret       string `json:"githubClientSecret"`
	ClearGitHubSecret        bool   `json:"clearGithubSecret"`
	GoogleEnabled            bool   `json:"googleEnabled"`
	GoogleClientID           string `json:"googleClientId"`
	GoogleClientSecret       string `json:"googleClientSecret"`
	ClearGoogleSecret        bool   `json:"clearGoogleSecret"`
	AuthRateLimit            int    `json:"authRateLimit"`
	AuthRateWindowSeconds    int    `json:"authRateWindowSeconds"`
}

type SMTPConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

type OAuthConfig struct {
	Provider     string
	ClientID     string
	ClientSecret string
	AuthorizeURL string
	TokenURL     string
	UserinfoURL  string
	EmailsURL    string
	Scopes       string
}

type PublicOAuthProvider struct {
	Provider string `json:"provider"`
	Label    string `json:"label"`
}

func (c SMTPConfig) Enabled() bool {
	return c.Host != "" && c.From != ""
}

type Store interface {
	Load(ctx context.Context) (Stored, bool, error)
	Save(ctx context.Context, value Stored) error
}
