package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/z9905080/go-clean-arch-of-echo-calendar/internal/api/domain/entity"
	"github.com/z9905080/go-clean-arch-of-echo-calendar/internal/api/domain/repository"
)

// eventUseCaseImpl implements EventUseCase
type eventUseCaseImpl struct {
	eventRepo repository.EventRepository
}

// NewEventUseCaseImpl creates a new event use case implementation
func NewEventUseCaseImpl(eventRepo repository.EventRepository) EventUseCase {
	return &eventUseCaseImpl{
		eventRepo: eventRepo,
	}
}

func (u *eventUseCaseImpl) CreateEvent(ctx context.Context, cmd CmdCreateEvent) (*EventCreated, error) {
	now := time.Now()
	event := &entity.Event{
		ID:          uuid.New().String(),
		Title:       cmd.Title,
		Description: cmd.Description,
		StartTime:   cmd.StartTime,
		EndTime:     cmd.EndTime,
		Location:    cmd.Location,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := u.eventRepo.Create(ctx, event); err != nil {
		return nil, err
	}

	return &EventCreated{Event: event}, nil
}

func (u *eventUseCaseImpl) GetEvent(ctx context.Context, cmd CmdGetEvent) (*EventGot, error) {
	event, err := u.eventRepo.GetByID(ctx, cmd.ID)
	if err != nil {
		return nil, err
	}

	return &EventGot{Event: event}, nil
}

func (u *eventUseCaseImpl) ListEvents(ctx context.Context, cmd CmdListEvents) (*EventsListed, error) {
	events, err := u.eventRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	return &EventsListed{Events: events}, nil
}

func (u *eventUseCaseImpl) UpdateEvent(ctx context.Context, cmd CmdUpdateEvent) (*EventUpdated, error) {
	event := &entity.Event{
		ID:          cmd.ID,
		Title:       cmd.Title,
		Description: cmd.Description,
		StartTime:   cmd.StartTime,
		EndTime:     cmd.EndTime,
		Location:    cmd.Location,
		UpdatedAt:   time.Now(),
	}

	if err := u.eventRepo.Update(ctx, event); err != nil {
		return nil, err
	}

	return &EventUpdated{Event: event}, nil
}

func (u *eventUseCaseImpl) DeleteEvent(ctx context.Context, cmd CmdDeleteEvent) (*EventDeleted, error) {
	if err := u.eventRepo.Delete(ctx, cmd.ID); err != nil {
		return nil, err
	}

	return &EventDeleted{Success: true}, nil
}
