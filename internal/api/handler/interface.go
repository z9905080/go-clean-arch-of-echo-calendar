package handler

import "github.com/labstack/echo/v4"

// EventHandler defines the HTTP handler interface for events
type EventHandler interface {
	CreateEvent(c echo.Context) error
	GetEvent(c echo.Context) error
	ListEvents(c echo.Context) error
	UpdateEvent(c echo.Context) error
	DeleteEvent(c echo.Context) error
}
