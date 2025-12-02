package service

import (
	"context"

	"github.com/z9905080/go-clean-arch-of-echo-calendar/internal/api/domain/entity"
)

// EventService defines the business logic interface for events
type EventService interface {
	CreateEvent(ctx context.Context, event *entity.Event) error
	GetEvent(ctx context.Context, id string) (*entity.Event, error)
	ListEvents(ctx context.Context) ([]*entity.Event, error)
	UpdateEvent(ctx context.Context, event *entity.Event) error
	DeleteEvent(ctx context.Context, id string) error
}
