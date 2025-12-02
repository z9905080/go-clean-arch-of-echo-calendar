package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// Router handles the registration of routes
type Router struct {
	eventHandler EventHandler
}

// NewRouter creates a new Router instance
func NewRouter(eventHandler EventHandler) *Router {
	return &Router{
		eventHandler: eventHandler,
	}
}

// Setup configures all routes and middleware for the Echo instance
func (r *Router) Setup(e *echo.Echo) {
	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})

	// API routes
	api := e.Group("/api/v1")
	{
		events := api.Group("/events")
		{
			events.POST("", r.eventHandler.CreateEvent)
			events.GET("", r.eventHandler.ListEvents)
			events.GET("/:id", r.eventHandler.GetEvent)
			events.PUT("/:id", r.eventHandler.UpdateEvent)
			events.DELETE("/:id", r.eventHandler.DeleteEvent)
		}
	}
}
