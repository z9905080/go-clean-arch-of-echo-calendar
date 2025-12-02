package main

import (
	"time"

	"github.com/google/wire"
	"github.com/labstack/echo/v4"
	"github.com/z9905080/go-clean-arch-of-echo-calendar/internal/api/domain/repository"
	"github.com/z9905080/go-clean-arch-of-echo-calendar/internal/api/handler"
	repositoryImpl "github.com/z9905080/go-clean-arch-of-echo-calendar/internal/api/repository"
	"github.com/z9905080/go-clean-arch-of-echo-calendar/internal/api/usecase"
)

// RepositorySet provides repository implementations
var RepositorySet = wire.NewSet(
	provideEventRepository,
)

// UseCaseSet provides use case implementations
var UseCaseSet = wire.NewSet(
	provideEventUseCase,
)

// HandlerSet provides handler implementations
var HandlerSet = wire.NewSet(
	provideEventHandler,
	provideRouter,
)

// ServerSet provides server setup
var ServerSet = wire.NewSet(
	provideEcho,
)

// AllProviderSets combines all provider sets
var AllProviderSets = wire.NewSet(
	RepositorySet,
	UseCaseSet,
	HandlerSet,
	ServerSet,
)

// provideEventRepository creates and returns an EventRepository
func provideEventRepository() repository.EventRepository {
	// Create base repository
	baseRepo := repositoryImpl.NewEventImpl()

	// Wrap with cache decorator
	// Cache size: 100, TTL: 5 minutes
	cachedRepo := repositoryImpl.NewCachedEventImpl(baseRepo, 100, 5*time.Minute)

	return cachedRepo
}

// provideEventUseCase creates and returns an EventUseCase
func provideEventUseCase(repo repository.EventRepository) usecase.EventUseCase {
	return usecase.NewEventUseCaseImpl(repo)
}

// provideEventHandler creates and returns an EventHandler
func provideEventHandler(uc usecase.EventUseCase) handler.EventHandler {
	return handler.NewEventHandlerImpl(uc)
}

// provideRouter creates and returns a Router
func provideRouter(eventHandler handler.EventHandler) *handler.Router {
	return handler.NewRouter(eventHandler)
}

// provideEcho creates and configures an Echo instance
func provideEcho(router *handler.Router) *echo.Echo {
	e := echo.New()

	// Setup routes and middleware through router
	router.Setup(e)

	return e
}
