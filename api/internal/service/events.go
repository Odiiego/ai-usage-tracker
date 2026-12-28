package service

import (
	"ai-usage-tracker/api/internal/domain"
	"context"
	"time"
)

type EventStore interface {
	Save(ctx context.Context, event domain.Event) error
	ListByDeveloper(ctx context.Context, developerID string, limit int32, token string) ([]domain.Event, string, error)
	ListByPeriod(ctx context.Context, developerID, period string) ([]domain.Event, error)
}

type Events struct {
	store EventStore
}

func NewEvents(store EventStore) *Events {
	return &Events{store: store}
}

func (s *Events) Register(ctx context.Context, in EventInput) (domain.Event, []FieldError, error) {
	event, fieldErrs := Validate(in, time.Now())
	if len(fieldErrs) > 0 {
		return domain.Event{}, fieldErrs, nil
	}
	if err := s.store.Save(ctx, event); err != nil {
		return domain.Event{}, nil, err
	}
	return event, nil, nil
}

func (s *Events) List(ctx context.Context, developerID string, limit int32, token string) ([]domain.Event, string, error) {
	return s.store.ListByDeveloper(ctx, developerID, limit, token)
}
