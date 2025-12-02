package repository

import (
	"context"

	"github.com/z9905080/go-clean-arch-of-echo-calendar/internal/api/domain/entity"
)

// EventRepository defines the interface for event data access
type EventRepository interface {
	Create(ctx context.Context, event *entity.Event) error
	GetByID(ctx context.Context, id string) (*entity.Event, error)
	List(ctx context.Context) ([]*entity.Event, error)
	Update(ctx context.Context, event *entity.Event) error
	Delete(ctx context.Context, id string) error
}
