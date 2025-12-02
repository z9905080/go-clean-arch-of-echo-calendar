package entity

import (
	"testing"
	"time"
)

func TestEvent(t *testing.T) {
	now := time.Now()
	event := &Event{
		ID:          "test-id",
		Title:       "Test Event",
		Description: "Test Description",
		StartTime:   now,
		EndTime:     now.Add(time.Hour),
		Location:    "Test Location",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if event.ID != "test-id" {
		t.Errorf("expected ID to be 'test-id', got %s", event.ID)
	}

	if event.Title != "Test Event" {
		t.Errorf("expected Title to be 'Test Event', got %s", event.Title)
	}
}
