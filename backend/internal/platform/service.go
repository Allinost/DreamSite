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

	if found {
		encrypted = existing.SMTPPasswordEncrypted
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

	stored := Stored{
		SMTPHost:                 strings.TrimSpace(input.SMTPHost),
		SMTPPort:                 defaultPort(input.SMTPPort),
		SMTPUsername:             strings.TrimSpace(input.SMTPUsername),
		SMTPPasswordEncrypted:    encrypted,
		SMTPFrom:                 strings.TrimSpace(input.SMTPFrom),
		PublicBaseURL:            strings.TrimRight(strings.TrimSpace(input.PublicBaseURL), "/"),
		WebBaseURL:               strings.TrimRight(strings.TrimSpace(input.WebBaseURL), "/"),
		EmailVerificationEnabled: input.EmailVerificationEnabled,
		UpdatedAt:                s.now().UTC(),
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
