# Coding Style Guide

This document outlines the coding conventions and best practices for this project.

## 📋 Table of Contents

- [Naming Conventions](#naming-conventions)
- [Code Organization](#code-organization)
- [Clean Architecture Principles](#clean-architecture-principles)
- [Error Handling](#error-handling)
- [Testing](#testing)
- [Comments and Documentation](#comments-and-documentation)
- [Best Practices](#best-practices)

## 🏷️ Naming Conventions

### Package Names

- Use **lowercase**, single-word names
- Avoid underscores or mixedCaps
- Be descriptive and concise

```go
// Good
package handler
package usecase
package repository

// Bad
package handlerPackage
package use_case
```

### File Names

- Use **snake_case** for file names
- Group related functionality

```
// Good
impl.go
cached_impl.go
dto.go
entity_test.go

// Bad
EventHandlerImplementation.go
CachedImpl.go
```

### Types and Structs

#### Interfaces

- Use **PascalCase**
- Name should describe the behavior
- Typically end with "-er" suffix or describe capability

```go
// Good
type EventRepository interface { ... }
type EventHandler interface { ... }
type EventUseCase interface { ... }

// Bad
type IEventRepository interface { ... }  // Don't use "I" prefix
type event_repository interface { ... }  // Wrong case
```

#### Implementation Structs

- Use **camelCase** with **"Impl"** suffix for private implementations
- First letter lowercase (unexported)

```go
// Good
type eventImpl struct { ... }
type eventUseCaseImpl struct { ... }
type cachedEventImpl struct { ... }

// Bad
type EventImpl struct { ... }              // Should be unexported
type event_impl struct { ... }             // Wrong case
type EventRepositoryImpl struct { ... }    // Too verbose
```

#### Constructor Functions

- Start with **"New"** prefix
- Use **PascalCase** for the rest
- Return interface type, not concrete type

```go
// Good
func NewEventImpl() repository.EventRepository { ... }
func NewEventUseCaseImpl(repo repository.EventRepository) usecase.EventUseCase { ... }
func NewRouter(handler EventHandler) *Router { ... }

// Bad
func newEventImpl() *eventImpl { ... }           // Should be exported
func CreateEventRepository() *eventImpl { ... }  // Use "New" prefix
func NewEvent() eventImpl { ... }                // Return interface, not struct
```

### Variables and Functions

#### Variables

- Use **camelCase** for local variables
- Use **PascalCase** for exported variables
- Use descriptive names

```go
// Good
eventID := "123"
var eventRepository repository.EventRepository
const MaxRetries = 3

// Bad
e := "123"                    // Too short
event_id := "123"             // Wrong case
EventID := "123"              // Exported when it shouldn't be (local var)
```

#### Functions

- Use **PascalCase** for exported functions
- Use **camelCase** for unexported functions
- Use verb-noun pattern

```go
// Good
func CreateEvent(ctx context.Context, cmd CmdCreateEvent) (*EventCreated, error)
func (r *eventImpl) GetByID(ctx context.Context, id string) (*entity.Event, error)

// Bad
func create_event()  // Wrong case
func Event()         // Missing verb
func GetEvent()      // Too generic, missing context
```

### DTOs (Data Transfer Objects)

#### Input DTOs (Commands)

- Prefix with **"Cmd"**
- Use **PascalCase**

```go
// Good
type CmdCreateEvent struct { ... }
type CmdGetEvent struct { ... }
type CmdUpdateEvent struct { ... }

// Bad
type CreateEventCommand struct { ... }   // Too verbose
type CreateEventInput struct { ... }     // Not following convention
type createEventCmd struct { ... }       // Should be exported
```

#### Output DTOs

- Use **past tense** or **passive voice**
- Use **PascalCase**

```go
// Good
type EventCreated struct { ... }
type EventGot struct { ... }
type EventsListed struct { ... }
type EventUpdated struct { ... }
type EventDeleted struct { ... }

// Bad
type CreateEventOutput struct { ... }    // Too verbose
type CreateEventResponse struct { ... }  // Use past tense
type EventCreateResult struct { ... }    // Wrong tense
```

## 📂 Code Organization

### Layer Structure

```
internal/api/
├── domain/           # Core business logic (innermost layer)
│   ├── entity/      # Business entities
│   ├── repository/  # Repository interfaces
│   └── service/     # Service interfaces
├── usecase/         # Application business rules
│   ├── interface.go # Use case interfaces
│   ├── dto.go       # Input/Output DTOs
│   └── usecase.go   # Use case implementations
├── repository/      # Data access implementations (outermost layer)
│   ├── impl.go
│   └── cached_impl.go
└── handler/         # Interface adapters
    ├── interface.go
    ├── impl.go
    └── router.go
```

### File Organization

#### Single Responsibility

Each file should have a single, clear purpose:

```go
// entity.go - Domain entities only
type Event struct { ... }

// repository.go - Repository interface only
type EventRepository interface { ... }

// impl.go - Implementation only
type eventImpl struct { ... }

// dto.go - All DTOs for the use case
type CmdCreateEvent struct { ... }
type EventCreated struct { ... }
```

#### Import Grouping

Group imports in this order:

```go
import (
    // 1. Standard library
    "context"
    "time"

    // 2. External dependencies
    "github.com/labstack/echo/v4"
    "github.com/google/uuid"

    // 3. Internal packages (domain first)
    "github.com/yourorg/project/internal/api/domain/entity"
    "github.com/yourorg/project/internal/api/domain/repository"
    "github.com/yourorg/project/internal/api/usecase"
)
```

## 🏗️ Clean Architecture Principles

### Dependency Rule

**Dependencies must point inward** - toward higher-level policies.

```
cmd/api → handler → usecase → domain ← repository
                                ↑
                                └─── (implements interfaces)
```

### Layer Responsibilities

#### Domain Layer (Core)
- Contains business entities and rules
- **NO external dependencies**
- Defines interfaces for data access
- Pure business logic only

```go
// ✓ Good - Domain entity
package entity

type Event struct {
    ID    string
    Title string
    // ... other fields
}

// ✓ Good - Domain interface
package repository

type EventRepository interface {
    Create(ctx context.Context, event *entity.Event) error
    GetByID(ctx context.Context, id string) (*entity.Event, error)
}
```

#### Use Case Layer (Application)
- Orchestrates business logic
- Uses domain entities and repository interfaces
- Defines Input/Output DTOs
- **NO dependencies on external frameworks**

```go
// ✓ Good - Use case implementation
package usecase

func (u *eventUseCaseImpl) CreateEvent(ctx context.Context, cmd CmdCreateEvent) (*EventCreated, error) {
    event := &entity.Event{
        ID:    uuid.New().String(),
        Title: cmd.Title,
        // ...
    }

    if err := u.eventRepo.Create(ctx, event); err != nil {
        return nil, err
    }

    return &EventCreated{Event: event}, nil
}
```

#### Repository Layer (Infrastructure)
- Implements domain repository interfaces
- Handles data persistence
- Can use external libraries (database drivers, cache, etc.)

```go
// ✓ Good - Repository implementation
package repository

type eventImpl struct {
    events map[string]*entity.Event
}

func (r *eventImpl) Create(ctx context.Context, event *entity.Event) error {
    r.events[event.ID] = event
    return nil
}
```

#### Handler Layer (Interface Adapters)
- Converts HTTP requests to use case commands
- Converts use case outputs to HTTP responses
- Handles HTTP-specific concerns (status codes, headers, etc.)

```go
// ✓ Good - Handler implementation
package handler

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
```

### Interface Design

#### Define Interfaces in the Layer That Uses Them

```go
// ✓ Good - Domain layer defines repository interface
package repository  // in domain/repository

type EventRepository interface {
    Create(ctx context.Context, event *entity.Event) error
}

// Implementation in infrastructure layer
package repository  // in api/repository

type eventImpl struct { ... }

func (r *eventImpl) Create(ctx context.Context, event *entity.Event) error {
    // implementation
}
```

#### Small, Focused Interfaces

```go
// ✓ Good - Single responsibility
type EventRepository interface {
    Create(ctx context.Context, event *entity.Event) error
    GetByID(ctx context.Context, id string) (*entity.Event, error)
    List(ctx context.Context) ([]*entity.Event, error)
    Update(ctx context.Context, event *entity.Event) error
    Delete(ctx context.Context, id string) error
}

// ✗ Bad - Too many responsibilities
type Repository interface {
    CreateEvent(...)
    CreateUser(...)
    CreateOrder(...)
    // ... too many methods
}
```

## 🚨 Error Handling

### Return Errors, Don't Panic

```go
// ✓ Good
func (r *eventImpl) GetByID(ctx context.Context, id string) (*entity.Event, error) {
    event, exists := r.events[id]
    if !exists {
        return nil, ErrEventNotFound
    }
    return event, nil
}

// ✗ Bad
func (r *eventImpl) GetByID(ctx context.Context, id string) *entity.Event {
    event, exists := r.events[id]
    if !exists {
        panic("event not found")  // Don't panic!
    }
    return event
}
```

### Define Custom Error Types

```go
// ✓ Good - Define custom errors
var (
    ErrEventNotFound = errors.New("event not found")
    ErrInvalidInput  = errors.New("invalid input")
)
```

### Error Wrapping

```go
// ✓ Good - Wrap errors with context
if err := r.repo.Create(ctx, event); err != nil {
    return nil, fmt.Errorf("failed to create event: %w", err)
}
```

## 🧪 Testing

### Test File Naming

```
entity.go       → entity_test.go
usecase.go      → usecase_test.go
main.go         → main_e2e_test.go
```

### Test Function Naming

```go
// ✓ Good
func TestEventUseCase_CreateEvent_Success(t *testing.T) { ... }
func TestEventUseCase_CreateEvent_WithInvalidInput(t *testing.T) { ... }

// ✗ Bad
func TestCreate(t *testing.T) { ... }  // Too generic
func Test1(t *testing.T) { ... }       // No description
```

### Table-Driven Tests

```go
// ✓ Good - Table-driven tests
func TestValidation(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        wantErr bool
    }{
        {"valid input", "valid", false},
        {"empty input", "", true},
        {"invalid input", "invalid", true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := Validate(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

### Use Test Suites for E2E Tests

```go
// ✓ Good - Using testify suite
type E2ETestSuite struct {
    suite.Suite
    server *echo.Echo
}

func (suite *E2ETestSuite) SetupSuite() {
    server, err := initializeServer()
    assert.NoError(suite.T(), err)
    suite.server = server
}

func (suite *E2ETestSuite) TestEventCRUDFlow() {
    // Test implementation
}

func TestE2ETestSuite(t *testing.T) {
    suite.Run(t, new(E2ETestSuite))
}
```

## 💬 Comments and Documentation

### Package Comments

```go
// ✓ Good - Package documentation
// Package usecase contains the application business logic layer.
// It orchestrates the flow of data and business rules.
package usecase
```

### Function Comments

```go
// ✓ Good - Document exported functions
// CreateEvent creates a new calendar event with the provided details.
// It generates a unique ID and timestamps automatically.
// Returns EventCreated on success or an error if creation fails.
func (u *eventUseCaseImpl) CreateEvent(ctx context.Context, cmd CmdCreateEvent) (*EventCreated, error) {
    // ...
}

// ✗ Bad - Don't state the obvious
// GetByID gets by ID
func (r *eventImpl) GetByID(ctx context.Context, id string) (*entity.Event, error) {
    // ...
}
```

### TODO Comments

```go
// ✓ Good - Specific TODO with context
// TODO(username): Add input validation for event dates
// TODO: Implement retry logic for failed repository calls

// ✗ Bad - Vague TODO
// TODO: fix this
// TODO: improve
```

## ✨ Best Practices

### Use Context

Always pass `context.Context` as the first parameter:

```go
// ✓ Good
func (u *eventUseCaseImpl) CreateEvent(ctx context.Context, cmd CmdCreateEvent) (*EventCreated, error)

// ✗ Bad
func (u *eventUseCaseImpl) CreateEvent(cmd CmdCreateEvent) (*EventCreated, error)
```

### Dependency Injection

Use constructor injection:

```go
// ✓ Good - Constructor injection
func NewEventUseCaseImpl(repo repository.EventRepository) usecase.EventUseCase {
    return &eventUseCaseImpl{
        eventRepo: repo,
    }
}

// ✗ Bad - Global variables
var globalRepo repository.EventRepository

func CreateEvent(...) {
    globalRepo.Create(...)
}
```

### Wire Provider Sets

Organize providers by layer:

```go
// ✓ Good - Organized provider sets
var RepositorySet = wire.NewSet(
    provideEventRepository,
)

var UseCaseSet = wire.NewSet(
    provideEventUseCase,
)

var HandlerSet = wire.NewSet(
    provideEventHandler,
    provideRouter,
)

var AllProviderSets = wire.NewSet(
    RepositorySet,
    UseCaseSet,
    HandlerSet,
    ServerSet,
)
```

### Decorator Pattern for Cross-Cutting Concerns

Use decorators for caching, logging, etc.:

```go
// ✓ Good - Decorator pattern for cache
type cachedEventImpl struct {
    repo  repository.EventRepository
    cache *lru.LRU[string, *entity.Event]
}

func NewCachedEventImpl(repo repository.EventRepository, size int, ttl time.Duration) repository.EventRepository {
    return &cachedEventImpl{
        repo:  repo,
        cache: lru.NewLRU[string, *entity.Event](size, nil, ttl),
    }
}
```

### Avoid Premature Optimization

```go
// ✓ Good - Simple and clear
func (r *eventImpl) List(ctx context.Context) ([]*entity.Event, error) {
    events := make([]*entity.Event, 0, len(r.events))
    for _, event := range r.events {
        events = append(events, event)
    }
    return events, nil
}

// ✗ Bad - Over-optimized without need
func (r *eventImpl) List(ctx context.Context) ([]*entity.Event, error) {
    // Complex optimization that's hard to read and maintain
    // when simple solution works fine
}
```

## 📚 References

- [Effective Go](https://golang.org/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Clean Architecture by Robert C. Martin](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md)
