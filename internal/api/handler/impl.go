package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/z9905080/go-clean-arch-of-echo-calendar/internal/api/usecase"
)

// eventHandlerImpl implements EventHandler
type eventHandlerImpl struct {
	eventUseCase usecase.EventUseCase
}

// NewEventHandlerImpl creates a new event handler implementation
func NewEventHandlerImpl(eventUseCase usecase.EventUseCase) EventHandler {
	return &eventHandlerImpl{
		eventUseCase: eventUseCase,
	}
}

func (h *eventHandlerImpl) CreateEvent(c echo.Context) error {
	var cmd usecase.CmdCreateEvent
	if err := c.Bind(&cmd); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	output, err := h.eventUseCase.CreateEvent(c.Request().Context(), cmd)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, output)
}

func (h *eventHandlerImpl) GetEvent(c echo.Context) error {
	cmd := usecase.CmdGetEvent{
		ID: c.Param("id"),
	}

	output, err := h.eventUseCase.GetEvent(c.Request().Context(), cmd)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, output)
}

func (h *eventHandlerImpl) ListEvents(c echo.Context) error {
	cmd := usecase.CmdListEvents{}

	output, err := h.eventUseCase.ListEvents(c.Request().Context(), cmd)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, output)
}

func (h *eventHandlerImpl) UpdateEvent(c echo.Context) error {
	var cmd usecase.CmdUpdateEvent
	if err := c.Bind(&cmd); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	cmd.ID = c.Param("id")

	output, err := h.eventUseCase.UpdateEvent(c.Request().Context(), cmd)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, output)
}

func (h *eventHandlerImpl) DeleteEvent(c echo.Context) error {
	cmd := usecase.CmdDeleteEvent{
		ID: c.Param("id"),
	}

	output, err := h.eventUseCase.DeleteEvent(c.Request().Context(), cmd)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, output)
}
