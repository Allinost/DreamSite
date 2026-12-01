package layout

import (
	"context"
	"time"
)

type Service struct {
	store Store
	now   func() time.Time
}

func NewService(store Store) *Service {
	return &Service{store: store, now: time.Now}
}

func (s *Service) Get(ctx context.Context, siteSlug string) (Layout, bool, error) {
	return s.store.Load(ctx, siteSlug)
}

func (s *Service) Save(ctx context.Context, siteSlug string, value Layout) (Layout, error) {
	if err := validate(value); err != nil {
		return Layout{}, err
	}

	normalized, err := normalize(value)

	if err != nil {
		return Layout{}, err
	}

	if err := s.store.Save(ctx, siteSlug, normalized); err != nil {
		return Layout{}, err
	}

	return normalized, nil
}
