package platform

import (
	"context"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"net/url"
	"strings"
	"time"

	"dreamsite/backend/internal/secrets"
)

type Service struct {
	store             Store
	cipher            *secrets.Cipher
	fallbackPublicURL string
	fallbackWebURL    string
	now               func() time.Time
}

func NewService(store Store, cipher *secrets.Cipher, fallbackPublicURL string, fallbackWebURL string) *Service {
	return &Service{
		store:             store,
		cipher:            cipher,
		fallbackPublicURL: strings.TrimRight(fallbackPublicURL, "/"),
		fallbackWebURL:    strings.TrimRight(fallbackWebURL, "/"),
		now:               time.Now,
	}
}

func (s *Service) Public(ctx context.Context) (Public, bool, error) {
	stored, found, err := s.store.Load(ctx)

	if err != nil || !found {
		return Public{
			SMTPPort:      "587",
			PublicBaseURL: s.fallbackPublicURL,
			WebBaseURL:    s.fallbackWebURL,
		}, found, err
	}

	return Public{
		SMTPHost:                 stored.SMTPHost,
		SMTPPort:                 defaultPort(stored.SMTPPort),
		SMTPUsername:             stored.SMTPUsername,
		HasSMTPPassword:          stored.SMTPPasswordEncrypted != "",
		SMTPFrom:                 stored.SMTPFrom,
		PublicBaseURL:            firstNonEmpty(stored.PublicBaseURL, s.fallbackPublicURL),
		WebBaseURL:               firstNonEmpty(stored.WebBaseURL, s.fallbackWebURL),
		EmailVerificationEnabled: stored.EmailVerificationEnabled,
		GitHubEnabled:            stored.GitHubEnabled,
		GitHubClientID:           stored.GitHubClientID,
		HasGitHubSecret:          stored.GitHubClientSecretEncrypted != "",
		GoogleEnabled:            stored.GoogleEnabled,
		GoogleClientID:           stored.GoogleClientID,
		HasGoogleSecret:          stored.GoogleClientSecretEncrypted != "",
		AuthRateLimit:            defaultRateLimit(stored.AuthRateLimit),
		AuthRateWindowSeconds:    defaultRateWindow(stored.AuthRateWindowSeconds),
		UpdatedAt:                stored.UpdatedAt,
	}, true, nil
}

func (s *Service) Save(ctx context.Context, input SaveInput) (Public, error) {
	if err := validate(input); err != nil {
		return Public{}, err
	}

	existing, found, err := s.store.Load(ctx)

	if err != nil {
		return Public{}, err
	}

	encrypted := ""
	githubSecret := ""
	googleSecret := ""

	if found {
		encrypted = existing.SMTPPasswordEncrypted
		githubSecret = existing.GitHubClientSecretEncrypted
		googleSecret = existing.GoogleClientSecretEncrypted
	}

	switch {
	case input.ClearSMTPPassword:
		encrypted = ""
	case strings.TrimSpace(input.SMTPPassword) != "":
		encrypted, err = s.cipher.Encrypt(strings.TrimSpace(input.SMTPPassword))

		if err != nil {
			return Public{}, fmt.Errorf("encrypt SMTP password: %w", err)
		}
	}

	switch {
	case input.ClearGitHubSecret:
		githubSecret = ""
	case strings.TrimSpace(input.GitHubClientSecret) != "":
		githubSecret, err = s.cipher.Encrypt(strings.TrimSpace(input.GitHubClientSecret))

		if err != nil {
			return Public{}, fmt.Errorf("encrypt GitHub client secret: %w", err)
		}
	}

	switch {
	case input.ClearGoogleSecret:
		googleSecret = ""
	case strings.TrimSpace(input.GoogleClientSecret) != "":
		googleSecret, err = s.cipher.Encrypt(strings.TrimSpace(input.GoogleClientSecret))

		if err != nil {
			return Public{}, fmt.Errorf("encrypt Google client secret: %w", err)
		}
	}

	stored := Stored{
		SMTPHost:                    strings.TrimSpace(input.SMTPHost),
		SMTPPort:                    defaultPort(input.SMTPPort),
		SMTPUsername:                strings.TrimSpace(input.SMTPUsername),
		SMTPPasswordEncrypted:       encrypted,
		SMTPFrom:                    strings.TrimSpace(input.SMTPFrom),
		PublicBaseURL:               strings.TrimRight(strings.TrimSpace(input.PublicBaseURL), "/"),
		WebBaseURL:                  strings.TrimRight(strings.TrimSpace(input.WebBaseURL), "/"),
		EmailVerificationEnabled:    input.EmailVerificationEnabled,
		GitHubEnabled:               input.GitHubEnabled,
		GitHubClientID:              strings.TrimSpace(input.GitHubClientID),
		GitHubClientSecretEncrypted: githubSecret,
		GoogleEnabled:               input.GoogleEnabled,
		GoogleClientID:              strings.TrimSpace(input.GoogleClientID),
		GoogleClientSecretEncrypted: googleSecret,
		AuthRateLimit:               defaultRateLimit(input.AuthRateLimit),
		AuthRateWindowSeconds:       defaultRateWindow(input.AuthRateWindowSeconds),
		UpdatedAt:                   s.now().UTC(),
	}

	if err := s.store.Save(ctx, stored); err != nil {
		return Public{}, err
	}

	public, _, err := s.Public(ctx)

	return public, err
}

func (s *Service) SMTP(ctx context.Context) (SMTPConfig, error) {
	stored, found, err := s.store.Load(ctx)

	if err != nil || !found {
		return SMTPConfig{}, err
	}

	password := ""

	if stored.SMTPPasswordEncrypted != "" {
		password, err = s.cipher.Decrypt(stored.SMTPPasswordEncrypted)

		if err != nil {
			return SMTPConfig{}, fmt.Errorf("decrypt SMTP password: %w", err)
		}
	}

	return SMTPConfig{
		Host:     strings.TrimSpace(stored.SMTPHost),
		Port:     defaultPort(stored.SMTPPort),
		Username: strings.TrimSpace(stored.SMTPUsername),
		Password: password,
		From:     strings.TrimSpace(stored.SMTPFrom),
	}, nil
}

func (s *Service) AuthRateLimit(ctx context.Context) (int, time.Duration) {
	stored, found, err := s.store.Load(ctx)

	if err != nil || !found {
		return 20, time.Minute
	}

	return defaultRateLimit(stored.AuthRateLimit), time.Duration(defaultRateWindow(stored.AuthRateWindowSeconds)) * time.Second
}

func (s *Service) EnabledOAuthProviders(ctx context.Context) ([]PublicOAuthProvider, error) {
	stored, found, err := s.store.Load(ctx)

	if err != nil || !found {
		return []PublicOAuthProvider{}, err
	}

	providers := make([]PublicOAuthProvider, 0, 2)

	if stored.GitHubEnabled {
		providers = append(providers, PublicOAuthProvider{Provider: "github", Label: "GitHub"})
	}

	if stored.GoogleEnabled {
		providers = append(providers, PublicOAuthProvider{Provider: "google", Label: "Google"})
	}

	return providers, nil
}

func (s *Service) OAuthConfig(ctx context.Context, provider string) (OAuthConfig, bool, error) {
	stored, found, err := s.store.Load(ctx)

	if err != nil || !found {
		return OAuthConfig{}, false, err
	}

	var (
		enabled     bool
		clientID    string
		secretValue string
		config      OAuthConfig
	)

	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "github":
		enabled = stored.GitHubEnabled
		clientID = stored.GitHubClientID
		secretValue = stored.GitHubClientSecretEncrypted
		config = OAuthConfig{
			Provider:     "github",
			AuthorizeURL: "https://github.com/login/oauth/authorize",
			TokenURL:     "https://github.com/login/oauth/access_token",
			UserinfoURL:  "https://api.github.com/user",
			EmailsURL:    "https://api.github.com/user/emails",
			Scopes:       "read:user user:email",
		}
	case "google":
		enabled = stored.GoogleEnabled
		clientID = stored.GoogleClientID
		secretValue = stored.GoogleClientSecretEncrypted
		config = OAuthConfig{
			Provider:     "google",
			AuthorizeURL: "https://accounts.google.com/o/oauth2/v2/auth",
			TokenURL:     "https://oauth2.googleapis.com/token",
			UserinfoURL:  "https://openidconnect.googleapis.com/v1/userinfo",
			Scopes:       "openid email profile",
		}
	default:
		return OAuthConfig{}, false, nil
	}

	if !enabled || clientID == "" || secretValue == "" {
		return OAuthConfig{}, false, nil
	}

	secret, err := s.cipher.Decrypt(secretValue)

	if err != nil {
		return OAuthConfig{}, false, fmt.Errorf("decrypt OAuth client secret: %w", err)
	}

	config.ClientID = clientID
	config.ClientSecret = secret

	return config, true, nil
}

func (s *Service) SendEmail(ctx context.Context, to []string, subject string, body string) error {
	config, err := s.SMTP(ctx)

	if err != nil {
		return err
	}

	if !config.Enabled() {
		return fmt.Errorf("SMTP 还没有配置")
	}

	address := net.JoinHostPort(config.Host, config.Port)
	encodedSubject := mime.QEncoding.Encode("UTF-8", subject)
	message := strings.Join([]string{
		"From: " + config.From,
		"To: " + strings.Join(to, ", "),
		"Subject: " + encodedSubject,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	var auth smtp.Auth

	if config.Username != "" {
		auth = smtp.PlainAuth("", config.Username, config.Password, config.Host)
	}

	if err := smtp.SendMail(address, auth, config.From, to, []byte(message)); err != nil {
		return fmt.Errorf("send mail: %w", err)
	}

	return nil
}

func validate(input SaveInput) error {
	for name, value := range map[string]string{
		"Public base URL": input.PublicBaseURL,
		"Web base URL":    input.WebBaseURL,
	} {
		trimmed := strings.TrimSpace(value)

		if trimmed == "" {
			continue
		}

		parsed, err := url.Parse(trimmed)

		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return fmt.Errorf("%s 必须是合法的 http/https URL", name)
		}
	}

	from := strings.TrimSpace(input.SMTPFrom)

	if from != "" && !strings.Contains(from, "@") {
		return fmt.Errorf("发件人邮箱格式不正确")
	}

	if input.GitHubEnabled && strings.TrimSpace(input.GitHubClientID) == "" {
		return fmt.Errorf("启用 GitHub 登录前需要填写 Client ID")
	}

	if input.GoogleEnabled && strings.TrimSpace(input.GoogleClientID) == "" {
		return fmt.Errorf("启用 Google 登录前需要填写 Client ID")
	}

	return nil
}

func defaultPort(value string) string {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return "587"
	}

	return trimmed
}

func firstNonEmpty(value string, fallback string) string {
	if strings.TrimSpace(value) != "" {
		return value
	}

	return fallback
}

func defaultRateLimit(value int) int {
	if value < 1 {
		return 20
	}

	if value > 1000 {
		return 1000
	}

	return value
}

func defaultRateWindow(value int) int {
	if value < 10 {
		return 60
	}

	if value > 3600 {
		return 3600
	}

	return value
}
