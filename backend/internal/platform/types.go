package platform

import (
	"context"
	"time"
)

type Stored struct {
	SMTPHost                 string
	SMTPPort                 string
	SMTPUsername             string
	SMTPPasswordEncrypted    string
	SMTPFrom                 string
	PublicBaseURL            string
	WebBaseURL               string
	EmailVerificationEnabled bool
	UpdatedAt                time.Time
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
}

type SMTPConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

func (c SMTPConfig) Enabled() bool {
	return c.Host != "" && c.From != ""
}

type Store interface {
	Load(ctx context.Context) (Stored, bool, error)
	Save(ctx context.Context, value Stored) error
}
