package auth

import (
	"context"
	"time"
)

const SessionCookieName = "ds_session"

type User struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"displayName"`
	CreatedAt   time.Time `json:"createdAt"`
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
}
