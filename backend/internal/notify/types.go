package notify

import (
	"context"
	"time"
)

type Stored struct {
	SiteSlug            string
	Enabled             bool
	LowThreshold        float64
	CooldownMinutes     int
	WebhookURLEncrypted string
	WebhookLast4        string
	WebhookFormat       string
	EmailRecipients     string
	LastAlertAt         time.Time
	UpdatedAt           time.Time
}

type Public struct {
	SiteSlug        string     `json:"site"`
	Enabled         bool       `json:"enabled"`
	LowThreshold    float64    `json:"lowThreshold"`
	CooldownMinutes int        `json:"cooldownMinutes"`
	HasWebhook      bool       `json:"hasWebhook"`
	WebhookLast4    string     `json:"webhookLast4"`
	WebhookFormat   string     `json:"webhookFormat"`
	EmailRecipients []string   `json:"emailRecipients"`
	LastAlertAt     *time.Time `json:"lastAlertAt,omitempty"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

type SaveInput struct {
	Enabled         bool     `json:"enabled"`
	LowThreshold    float64  `json:"lowThreshold"`
	CooldownMinutes int      `json:"cooldownMinutes"`
	WebhookURL      string   `json:"webhookUrl"`
	ClearWebhook    bool     `json:"clearWebhook"`
	WebhookFormat   string   `json:"webhookFormat"`
	EmailRecipients []string `json:"emailRecipients"`
}

type Result struct {
	Sent    []string `json:"sent"`
	Skipped string   `json:"skipped,omitempty"`
	Errors  []string `json:"errors,omitempty"`
}

type Store interface {
	Load(ctx context.Context, siteSlug string) (Stored, bool, error)
	Save(ctx context.Context, siteSlug string, value Stored) error
	MarkAlert(ctx context.Context, siteSlug string, at time.Time) error
}
