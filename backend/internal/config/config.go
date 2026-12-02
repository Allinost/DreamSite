package config

import (
	"log/slog"
	"os"
	"strconv"
	"strings"
)

type AIConfig struct {
	Provider            string
	BaseURL             string
	APIKey              string
	Model               string
	PlatformBindingName string
	OllamaBaseURL       string
	OllamaEmbedModel    string
	EmbeddingDim        int
	NewAPISystemToken   string
	NewAPIUserID        string
}

type SMTPConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

type Config struct {
	Addr           string
	Env            string
	SiteSlug       string
	AllowedOrigins []string
	SecretKey      string
	AdminToken     string
	DatabaseURL    string
	PublicBaseURL  string
	WebBaseURL     string
	AI             AIConfig
	SMTP           SMTPConfig
}

func Load() Config {
	envName := env("DS_ENV", "development")
	adminToken := env("DS_ADMIN_TOKEN", "")

	if adminToken == "" && envName == "development" {
		adminToken = "dev-admin-token"
	}

	return Config{
		Addr:           env("DS_ADDR", ":8080"),
		Env:            envName,
		SiteSlug:       env("DS_SITE_SLUG", "wang-palace-demo"),
		AllowedOrigins: split(env("DS_ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")),
		SecretKey:      env("DS_SECRET_KEY", ""),
		AdminToken:     adminToken,
		DatabaseURL:    env("DATABASE_URL", ""),
		PublicBaseURL:  strings.TrimRight(env("DS_PUBLIC_BASE_URL", "http://localhost:8080"), "/"),
		WebBaseURL:     strings.TrimRight(env("DS_WEB_BASE_URL", "http://localhost:5173"), "/"),
		AI: AIConfig{
			Provider:            env("AI_PROVIDER", "new-api"),
			BaseURL:             env("AI_BASE_URL", ""),
			APIKey:              env("AI_API_KEY", ""),
			Model:               env("AI_MODEL", ""),
			PlatformBindingName: env("AI_PLATFORM_BINDING_NAME", "platform-default"),
			OllamaBaseURL:       env("OLLAMA_BASE_URL", "http://localhost:11434"),
			OllamaEmbedModel:    env("OLLAMA_EMBED_MODEL", "bge-m3"),
			EmbeddingDim:        envInt("EMBEDDING_DIM", 1024),
			NewAPISystemToken:   env("NEW_API_SYSTEM_TOKEN", ""),
			NewAPIUserID:        env("NEW_API_USER_ID", ""),
		},
		SMTP: SMTPConfig{
			Host:     env("DS_SMTP_HOST", ""),
			Port:     env("DS_SMTP_PORT", "587"),
			Username: env("DS_SMTP_USERNAME", ""),
			Password: env("DS_SMTP_PASSWORD", ""),
			From:     env("DS_SMTP_FROM", ""),
		},
	}
}

func (c Config) IsDevelopment() bool {
	return c.Env == "development"
}

func (c Config) LogLevel() slog.Level {
	if c.IsDevelopment() {
		return slog.LevelDebug
	}

	return slog.LevelInfo
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}

	return fallback
}

func envInt(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))

	if raw == "" {
		return fallback
	}

	value, err := strconv.Atoi(raw)

	if err != nil || value <= 0 {
		return fallback
	}

	return value
}

func split(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))

	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}

	return result
}
