package identity

import (
	"context"
	"errors"
	"time"
)

var (
	errDisplayNameRequired   = errors.New("user.displayName is required")
	errCharacterNameRequired = errors.New("character.name is required")
)

type Service struct {
	store Store
	now   func() time.Time
}

func NewService(store Store) *Service {
	return &Service{store: store, now: time.Now}
}

func (s *Service) Get(ctx context.Context, siteSlug string) (Identity, bool, error) {
	return s.store.Load(ctx, siteSlug)
}

func (s *Service) Save(ctx context.Context, siteSlug string, value Identity) (Identity, error) {
	if err := validate(value); err != nil {
		return Identity{}, err
	}

	normalized := normalize(value)

	if err := s.store.Save(ctx, siteSlug, normalized); err != nil {
		return Identity{}, err
	}

	return normalized, nil
}
