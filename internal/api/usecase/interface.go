package usecase

import "context"

// EventUseCase defines the use case interface for events
type EventUseCase interface {
	CreateEvent(ctx context.Context, cmd CmdCreateEvent) (*EventCreated, error)
	GetEvent(ctx context.Context, cmd CmdGetEvent) (*EventGot, error)
	ListEvents(ctx context.Context, cmd CmdListEvents) (*EventsListed, error)
	UpdateEvent(ctx context.Context, cmd CmdUpdateEvent) (*EventUpdated, error)
	DeleteEvent(ctx context.Context, cmd CmdDeleteEvent) (*EventDeleted, error)
}
