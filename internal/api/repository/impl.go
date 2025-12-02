package repository

import (
	"context"
	"errors"
	"sync"

	"github.com/z9905080/go-clean-arch-of-echo-calendar/internal/api/domain/entity"
	"github.com/z9905080/go-clean-arch-of-echo-calendar/internal/api/domain/repository"
)

var (
	ErrEventNotFound = errors.New("event not found")
)

// eventImpl is an in-memory implementation of EventRepository
type eventImpl struct {
	mu     sync.RWMutex
	events map[string]*entity.Event
}

// NewEventImpl creates a new event repository implementation
func NewEventImpl() repository.EventRepository {
	return &eventImpl{
		events: make(map[string]*entity.Event),
	}
}

func (r *eventImpl) Create(ctx context.Context, event *entity.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.events[event.ID] = event
	return nil
}

func (r *eventImpl) GetByID(ctx context.Context, id string) (*entity.Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	event, exists := r.events[id]
	if !exists {
		return nil, ErrEventNotFound
	}

	return event, nil
}

func (r *eventImpl) List(ctx context.Context) ([]*entity.Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	events := make([]*entity.Event, 0, len(r.events))
	for _, event := range r.events {
		events = append(events, event)
	}

	return events, nil
}

func (r *eventImpl) Update(ctx context.Context, event *entity.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.events[event.ID]; !exists {
		return ErrEventNotFound
	}

	r.events[event.ID] = event
	return nil
}

func (r *eventImpl) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.events[id]; !exists {
		return ErrEventNotFound
	}

	delete(r.events, id)
	return nil
}
