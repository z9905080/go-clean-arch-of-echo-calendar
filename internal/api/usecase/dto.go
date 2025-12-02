package usecase

import (
	"time"

	"github.com/z9905080/go-clean-arch-of-echo-calendar/internal/api/domain/entity"
)

// CmdCreateEvent is the input for CreateEvent
type CmdCreateEvent struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	Location    string    `json:"location"`
}

// EventCreated is the output for CreateEvent
type EventCreated struct {
	Event *entity.Event `json:"event"`
}

// CmdGetEvent is the input for GetEvent
type CmdGetEvent struct {
	ID string `json:"id"`
}

// EventGot is the output for GetEvent
type EventGot struct {
	Event *entity.Event `json:"event"`
}

// CmdListEvents is the input for ListEvents
type CmdListEvents struct {
	// Add filtering parameters here if needed
}

// EventsListed is the output for ListEvents
type EventsListed struct {
	Events []*entity.Event `json:"events"`
}

// CmdUpdateEvent is the input for UpdateEvent
type CmdUpdateEvent struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	Location    string    `json:"location"`
}

// EventUpdated is the output for UpdateEvent
type EventUpdated struct {
	Event *entity.Event `json:"event"`
}

// CmdDeleteEvent is the input for DeleteEvent
type CmdDeleteEvent struct {
	ID string `json:"id"`
}

// EventDeleted is the output for DeleteEvent
type EventDeleted struct {
	Success bool `json:"success"`
}
