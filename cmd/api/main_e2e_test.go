package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"github.com/z9905080/go-clean-arch-of-echo-calendar/internal/api/usecase"
)

type E2ETestSuite struct {
	suite.Suite
	server *echo.Echo
}

func (suite *E2ETestSuite) SetupSuite() {
	// Initialize server using Wire
	server, err := initializeServer()
	assert.NoError(suite.T(), err)
	suite.server = server
}

func (suite *E2ETestSuite) TestHealthCheck() {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	suite.server.ServeHTTP(rec, req)

	assert.Equal(suite.T(), http.StatusOK, rec.Code)

	var response map[string]string
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "ok", response["status"])
}

func (suite *E2ETestSuite) TestEventCRUDFlow() {
	t := suite.T()

	// Test 1: Create Event
	createCmd := usecase.CmdCreateEvent{
		Title:       "Team Meeting",
		Description: "Weekly team sync",
		StartTime:   time.Now().Add(24 * time.Hour),
		EndTime:     time.Now().Add(25 * time.Hour),
		Location:    "Conference Room A",
	}

	createBody, _ := json.Marshal(createCmd)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewBuffer(createBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()

	suite.server.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)

	var createResponse usecase.EventCreated
	err := json.Unmarshal(rec.Body.Bytes(), &createResponse)
	assert.NoError(t, err)
	assert.NotEmpty(t, createResponse.Event.ID)
	assert.Equal(t, "Team Meeting", createResponse.Event.Title)
	assert.Equal(t, "Weekly team sync", createResponse.Event.Description)
	assert.Equal(t, "Conference Room A", createResponse.Event.Location)

	eventID := createResponse.Event.ID

	// Test 2: Get Event by ID
	req = httptest.NewRequest(http.MethodGet, "/api/v1/events/"+eventID, nil)
	rec = httptest.NewRecorder()

	suite.server.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var getResponse usecase.EventGot
	err = json.Unmarshal(rec.Body.Bytes(), &getResponse)
	assert.NoError(t, err)
	assert.Equal(t, eventID, getResponse.Event.ID)
	assert.Equal(t, "Team Meeting", getResponse.Event.Title)

	// Test 3: List Events
	req = httptest.NewRequest(http.MethodGet, "/api/v1/events", nil)
	rec = httptest.NewRecorder()

	suite.server.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var listResponse usecase.EventsListed
	err = json.Unmarshal(rec.Body.Bytes(), &listResponse)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, len(listResponse.Events), 1)

	// Verify our event is in the list
	found := false
	for _, event := range listResponse.Events {
		if event.ID == eventID {
			found = true
			break
		}
	}
	assert.True(t, found, "Created event should be in the list")

	// Test 4: Update Event
	updateCmd := usecase.CmdUpdateEvent{
		ID:          eventID,
		Title:       "Updated Team Meeting",
		Description: "Updated description",
		StartTime:   time.Now().Add(24 * time.Hour),
		EndTime:     time.Now().Add(26 * time.Hour),
		Location:    "Conference Room B",
	}

	updateBody, _ := json.Marshal(updateCmd)
	req = httptest.NewRequest(http.MethodPut, "/api/v1/events/"+eventID, bytes.NewBuffer(updateBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()

	suite.server.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var updateResponse usecase.EventUpdated
	err = json.Unmarshal(rec.Body.Bytes(), &updateResponse)
	assert.NoError(t, err)
	assert.Equal(t, eventID, updateResponse.Event.ID)
	assert.Equal(t, "Updated Team Meeting", updateResponse.Event.Title)
	assert.Equal(t, "Updated description", updateResponse.Event.Description)
	assert.Equal(t, "Conference Room B", updateResponse.Event.Location)

	// Test 5: Delete Event
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/events/"+eventID, nil)
	rec = httptest.NewRecorder()

	suite.server.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var deleteResponse usecase.EventDeleted
	err = json.Unmarshal(rec.Body.Bytes(), &deleteResponse)
	assert.NoError(t, err)
	assert.True(t, deleteResponse.Success)

	// Test 6: Verify Event is Deleted
	req = httptest.NewRequest(http.MethodGet, "/api/v1/events/"+eventID, nil)
	rec = httptest.NewRecorder()

	suite.server.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func (suite *E2ETestSuite) TestCreateEventValidation() {
	t := suite.T()

	// Test with invalid JSON
	req := httptest.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewBufferString("invalid json"))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()

	suite.server.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func (suite *E2ETestSuite) TestGetNonExistentEvent() {
	t := suite.T()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/events/non-existent-id", nil)
	rec := httptest.NewRecorder()

	suite.server.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func (suite *E2ETestSuite) TestCacheWorking() {
	t := suite.T()

	// Create an event
	createCmd := usecase.CmdCreateEvent{
		Title:       "Cache Test Event",
		Description: "Testing cache functionality",
		StartTime:   time.Now().Add(24 * time.Hour),
		EndTime:     time.Now().Add(25 * time.Hour),
		Location:    "Test Location",
	}

	createBody, _ := json.Marshal(createCmd)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewBuffer(createBody))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()

	suite.server.ServeHTTP(rec, req)

	var createResponse usecase.EventCreated
	json.Unmarshal(rec.Body.Bytes(), &createResponse)
	eventID := createResponse.Event.ID

	// Get the event multiple times (should hit cache)
	for i := 0; i < 3; i++ {
		req = httptest.NewRequest(http.MethodGet, "/api/v1/events/"+eventID, nil)
		rec = httptest.NewRecorder()

		suite.server.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)

		var getResponse usecase.EventGot
		err := json.Unmarshal(rec.Body.Bytes(), &getResponse)
		assert.NoError(t, err)
		assert.Equal(t, eventID, getResponse.Event.ID)
		assert.Equal(t, "Cache Test Event", getResponse.Event.Title)
	}

	// Clean up
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/events/"+eventID, nil)
	rec = httptest.NewRecorder()
	suite.server.ServeHTTP(rec, req)
}

func TestE2ETestSuite(t *testing.T) {
	suite.Run(t, new(E2ETestSuite))
}
