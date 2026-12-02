package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/smtp"
	"net/url"
	"strings"
	"time"

	"dreamsite/backend/internal/quota"
	"dreamsite/backend/internal/secrets"
)

const (
	defaultLowThreshold    = 5
	defaultCooldownMinutes = 60
)

type SMTPConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

func (c SMTPConfig) Enabled() bool {
	return strings.TrimSpace(c.Host) != "" && strings.TrimSpace(c.From) != ""
}

type SMTPProvider func(ctx context.Context) SMTPConfig

type Service struct {
	store        Store
	cipher       *secrets.Cipher
	smtpProvider SMTPProvider
	httpClient   *http.Client
	now          func() time.Time
	logger       *slog.Logger
}

func NewService(store Store, cipher *secrets.Cipher, smtp SMTPConfig, logger *slog.Logger) *Service {
	return NewServiceWithProvider(store, cipher, func(ctx context.Context) SMTPConfig {
		return smtp
	}, logger)
}

func NewServiceWithProvider(store Store, cipher *secrets.Cipher, provider SMTPProvider, logger *slog.Logger) *Service {
	return &Service{
		store:        store,
		cipher:       cipher,
		smtpProvider: provider,
		httpClient:   &http.Client{Timeout: 10 * time.Second},
		now:          time.Now,
		logger:       logger,
	}
}

func (s *Service) Public(ctx context.Context, siteSlug string) (Public, bool, error) {
	stored, found, err := s.store.Load(ctx, siteSlug)

	if err != nil || !found {
		return Public{}, found, err
	}

	return s.public(stored), true, nil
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
	lastAlertAt := time.Time{}

	if found {
		encrypted = existing.WebhookURLEncrypted
		last4 = existing.WebhookLast4
		lastAlertAt = existing.LastAlertAt
	}

	switch {
	case input.ClearWebhook:
		encrypted = ""
		last4 = ""
	case strings.TrimSpace(input.WebhookURL) != "":
		webhookURL := strings.TrimSpace(input.WebhookURL)
		encrypted, err = s.cipher.Encrypt(webhookURL)

		if err != nil {
			return Public{}, fmt.Errorf("encrypt notification webhook: %w", err)
		}

		last4 = secrets.Last4(webhookURL)
	}

	now := s.now().UTC()
	stored := Stored{
		SiteSlug:            siteSlug,
		Enabled:             input.Enabled,
		LowThreshold:        normalizeThreshold(input.LowThreshold),
		CooldownMinutes:     normalizeCooldown(input.CooldownMinutes),
		WebhookURLEncrypted: encrypted,
		WebhookLast4:        last4,
		WebhookFormat:       normalizeFormat(input.WebhookFormat),
		EmailRecipients:     strings.Join(normalizeRecipients(input.EmailRecipients), ","),
		LastAlertAt:         lastAlertAt,
		UpdatedAt:           now,
	}

	if err := s.store.Save(ctx, siteSlug, stored); err != nil {
		return Public{}, err
	}

	return s.public(stored), nil
}

func (s *Service) Evaluate(ctx context.Context, siteSlug string, snapshot quota.Snapshot) (Result, error) {
	stored, found, err := s.store.Load(ctx, siteSlug)

	if err != nil {
		return Result{}, err
	}

	if !found || !stored.Enabled {
		return Result{Skipped: "disabled"}, nil
	}

	if snapshot.Unlimited || snapshot.Remaining > stored.LowThreshold {
		return Result{Skipped: "above-threshold"}, nil
	}

	now := s.now().UTC()

	if !stored.LastAlertAt.IsZero() &&
		now.Sub(stored.LastAlertAt) < time.Duration(stored.CooldownMinutes)*time.Minute {
		return Result{Skipped: "cooldown"}, nil
	}

	result := s.send(ctx, stored, snapshot, false)

	if len(result.Sent) > 0 {
		if err := s.store.MarkAlert(ctx, siteSlug, now); err != nil && s.logger != nil {
			s.logger.Warn("record quota alert failed", "site", siteSlug, "error", err)
		}
	}

	return result, nil
}

func (s *Service) Test(ctx context.Context, siteSlug string) (Result, error) {
	stored, found, err := s.store.Load(ctx, siteSlug)

	if err != nil {
		return Result{}, err
	}

	if !found {
		return Result{}, fmt.Errorf("还没有保存通知配置")
	}

	snapshot := quota.Snapshot{
		Source:    "test",
		Remaining: 0,
		Used:      0,
		Granted:   0,
		Currency:  "USD",
		CheckedAt: s.now().UTC(),
	}

	result := s.send(ctx, stored, snapshot, true)

	if len(result.Sent) == 0 {
		if len(result.Errors) > 0 {
			return result, fmt.Errorf("%s", strings.Join(result.Errors, "；"))
		}

		return result, fmt.Errorf("没有可用的通知渠道")
	}

	return result, nil
}

func (s *Service) send(ctx context.Context, stored Stored, snapshot quota.Snapshot, test bool) Result {
	result := Result{Sent: []string{}}
	alert := buildAlert(stored, snapshot, test)

	if stored.WebhookURLEncrypted != "" {
		webhookURL, err := s.cipher.Decrypt(stored.WebhookURLEncrypted)

		if err != nil {
			result.Errors = append(result.Errors, "webhook 解密失败")
		} else if err := s.sendWebhook(ctx, webhookURL, stored.WebhookFormat, alert); err != nil {
			result.Errors = append(result.Errors, "webhook: "+err.Error())
		} else {
			result.Sent = append(result.Sent, "webhook")
		}
	}

	recipients := splitRecipients(stored.EmailRecipients)

	if len(recipients) > 0 {
		if err := s.sendEmail(ctx, recipients, alert); err != nil {
			result.Errors = append(result.Errors, "email: "+err.Error())
		} else {
			result.Sent = append(result.Sent, "email")
		}
	}

	if len(result.Sent) == 0 && len(result.Errors) == 0 {
		result.Skipped = "no-channel"
	}

	return result
}

func (s *Service) sendWebhook(ctx context.Context, webhookURL string, format string, alert Alert) error {
	var payload any

	switch format {
	case "wecom", "dingtalk":
		payload = map[string]any{
			"msgtype": "text",
			"text":    map[string]string{"content": alert.Message},
		}
	default:
		payload = map[string]any{
			"type":      "quota.low",
			"site":      alert.Site,
			"remaining": alert.Remaining,
			"used":      alert.Used,
			"granted":   alert.Granted,
			"currency":  alert.Currency,
			"threshold": alert.Threshold,
			"checkedAt": alert.CheckedAt,
			"message":   alert.Message,
		}
	}

	body, err := json.Marshal(payload)

	if err != nil {
		return fmt.Errorf("encode payload: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(body))

	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")

	response, err := s.httpClient.Do(request)

	if err != nil {
		return fmt.Errorf("post webhook: %w", err)
	}

	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(response.Body, 1024))

		return fmt.Errorf("webhook returned %d: %s", response.StatusCode, strings.TrimSpace(string(message)))
	}

	return nil
}

func (s *Service) sendEmail(ctx context.Context, recipients []string, alert Alert) error {
	config := SMTPConfig{}

	if s.smtpProvider != nil {
		config = s.smtpProvider(ctx)
	}

	if !config.Enabled() {
		return fmt.Errorf("SMTP 未配置")
	}

	port := strings.TrimSpace(config.Port)

	if port == "" {
		port = "587"
	}

	address := net.JoinHostPort(config.Host, port)
	subject := mime.QEncoding.Encode("UTF-8", "DreamSite API 余量提醒")

	message := strings.Join([]string{
		"From: " + config.From,
		"To: " + strings.Join(recipients, ", "),
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		alert.Message,
	}, "\r\n")

	var auth smtp.Auth

	if strings.TrimSpace(config.Username) != "" {
		auth = smtp.PlainAuth("", config.Username, config.Password, config.Host)
	}

	if err := smtp.SendMail(address, auth, config.From, recipients, []byte(message)); err != nil {
		return fmt.Errorf("send mail: %w", err)
	}

	return nil
}

func (s *Service) public(stored Stored) Public {
	value := Public{
		SiteSlug:        stored.SiteSlug,
		Enabled:         stored.Enabled,
		LowThreshold:    stored.LowThreshold,
		CooldownMinutes: stored.CooldownMinutes,
		HasWebhook:      stored.WebhookURLEncrypted != "",
		WebhookLast4:    stored.WebhookLast4,
		WebhookFormat:   normalizeFormat(stored.WebhookFormat),
		EmailRecipients: splitRecipients(stored.EmailRecipients),
		UpdatedAt:       stored.UpdatedAt,
	}

	if !stored.LastAlertAt.IsZero() {
		lastAlertAt := stored.LastAlertAt
		value.LastAlertAt = &lastAlertAt
	}

	return value
}

type Alert struct {
	Site      string
	Remaining float64
	Used      float64
	Granted   float64
	Currency  string
	Threshold float64
	CheckedAt time.Time
	Message   string
}

func buildAlert(stored Stored, snapshot quota.Snapshot, test bool) Alert {
	currency := snapshot.Currency

	if currency == "" {
		currency = "USD"
	}

	lines := []string{
		"【DreamSite】API 余量偏低",
		"站点：" + stored.SiteSlug,
		"剩余：" + formatMoney(snapshot.Remaining, currency),
		"已用：" + formatMoney(snapshot.Used, currency),
		"总额：" + formatMoney(snapshot.Remaining+snapshot.Used, currency),
		"阈值：" + formatMoney(stored.LowThreshold, currency),
		"时间：" + snapshot.CheckedAt.Format(time.RFC3339),
	}

	if test {
		lines = append([]string{"这是一条测试通知。"}, lines...)
	}

	return Alert{
		Site:      stored.SiteSlug,
		Remaining: snapshot.Remaining,
		Used:      snapshot.Used,
		Granted:   snapshot.Granted,
		Currency:  currency,
		Threshold: stored.LowThreshold,
		CheckedAt: snapshot.CheckedAt,
		Message:   strings.Join(lines, "\n"),
	}
}

func formatMoney(value float64, currency string) string {
	symbol := ""

	switch currency {
	case "USD":
		symbol = "$"
	case "CNY":
		symbol = "¥"
	}

	return fmt.Sprintf("%s%.2f %s", symbol, value, currency)
}

func validate(input SaveInput) error {
	if input.LowThreshold < 0 {
		return fmt.Errorf("低余额阈值不能为负数")
	}

	if input.CooldownMinutes < 0 || input.CooldownMinutes > 1440 {
		return fmt.Errorf("提醒冷却时间需在 0–1440 分钟之间")
	}

	switch normalizeFormat(input.WebhookFormat) {
	case "generic", "wecom", "dingtalk":
	default:
		return fmt.Errorf("不支持的通知格式 %q", input.WebhookFormat)
	}

	if strings.TrimSpace(input.WebhookURL) != "" {
		parsed, err := url.Parse(strings.TrimSpace(input.WebhookURL))

		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return fmt.Errorf("webhook 地址必须是合法的 http/https URL")
		}
	}

	for _, recipient := range normalizeRecipients(input.EmailRecipients) {
		if !strings.Contains(recipient, "@") {
			return fmt.Errorf("邮箱格式不正确：%s", recipient)
		}
	}

	return nil
}

func normalizeThreshold(value float64) float64 {
	if value < 0 {
		return 0
	}

	return value
}

func normalizeCooldown(value int) int {
	if value <= 0 {
		return defaultCooldownMinutes
	}

	if value > 1440 {
		return 1440
	}

	return value
}

func normalizeFormat(value string) string {
	format := strings.TrimSpace(value)

	switch format {
	case "wecom", "dingtalk":
		return format
	default:
		return "generic"
	}
}

func normalizeRecipients(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{})

	for _, value := range values {
		for _, part := range strings.FieldsFunc(value, func(r rune) bool {
			return r == ',' || r == ';' || r == '\n' || r == '\r' || r == ' '
		}) {
			recipient := strings.TrimSpace(part)

			if recipient == "" {
				continue
			}

			if _, ok := seen[recipient]; ok {
				continue
			}

			seen[recipient] = struct{}{}
			result = append(result, recipient)
		}
	}

	return result
}

func splitRecipients(value string) []string {
	return normalizeRecipients([]string{value})
}
