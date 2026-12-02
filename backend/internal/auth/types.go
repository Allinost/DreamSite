package auth

import (
	"context"
	"time"
)

const SessionCookieName = "ds_session"

type User struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	DisplayName   string    `json:"displayName"`
	EmailVerified bool      `json:"emailVerified"`
	CreatedAt     time.Time `json:"createdAt"`
}

type Site struct {
	ID        string    `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"createdAt"`
}

type Store interface {
	CreateUser(ctx context.Context, email string, passwordHash string, displayName string) (User, error)
	FindUserByEmail(ctx context.Context, email string) (User, string, bool, error)
	FindUserByID(ctx context.Context, id string) (User, bool, error)
	CreateSession(ctx context.Context, userID string, tokenHash string, expiresAt time.Time) error
	FindSession(ctx context.Context, tokenHash string) (User, bool, error)
	DeleteSession(ctx context.Context, tokenHash string) error
	ListSites(ctx context.Context, userID string) ([]Site, error)
	CreateSite(ctx context.Context, userID string, slug string, name string) (Site, error)
	SiteRole(ctx context.Context, userID string, slug string) (string, bool, error)
	SetEmailVerified(ctx context.Context, userID string) error
	UpdatePassword(ctx context.Context, userID string, passwordHash string) error
	CreateAuthToken(ctx context.Context, userID string, kind string, hash string, expiresAt time.Time) error
	ConsumeAuthToken(ctx context.Context, kind string, hash string) (string, bool, error)
	FindUserByOAuth(ctx context.Context, provider string, accountID string) (User, bool, error)
	LinkOAuthAccount(ctx context.Context, userID string, provider string, accountID string) error
}
