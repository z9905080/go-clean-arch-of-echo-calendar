# Go Clean Architecture - Calendar API

A RESTful API for calendar events built with Clean Architecture principles using Go, Echo framework, and Wire for dependency injection.

## 🏗️ Architecture

This project follows **Clean Architecture** with clear separation of concerns:

```
┌─────────────────────────────────────────────────────┐
│                   Presentation Layer                 │
│            (Handler - HTTP Interface)                │
└─────────────────┬───────────────────────────────────┘
                  │
┌─────────────────▼───────────────────────────────────┐
│                  Application Layer                   │
│              (Use Case - Business Logic)             │
└─────────────────┬───────────────────────────────────┘
                  │
┌─────────────────▼───────────────────────────────────┐
│                   Domain Layer                       │
│        (Entity, Repository Interface, Service)       │
└─────────────────┬───────────────────────────────────┘
                  │
┌─────────────────▼───────────────────────────────────┐
│              Infrastructure Layer                    │
│            (Repository Implementation)               │
└─────────────────────────────────────────────────────┘
```

### Key Principles

- **Dependency Inversion**: Dependencies point inward
- **Separation of Concerns**: Each layer has a single responsibility
- **Testability**: Easy to test each layer independently
- **Maintainability**: Clear structure makes code easy to understand and modify

## 📋 Features

- ✅ RESTful API for calendar events (CRUD operations)
- ✅ Clean Architecture with proper layer separation
- ✅ Dependency Injection using Google Wire
- ✅ LRU Cache with TTL support
- ✅ Graceful shutdown
- ✅ E2E testing
- ✅ Middleware (CORS, Logger, Recover)
- ✅ CLI using Cobra

## 🛠️ Tech Stack

- **Language**: Go 1.24+
- **Web Framework**: Echo v4
- **Dependency Injection**: Wire
- **CLI**: Cobra
- **Cache**: golang-lru/v2
- **Testing**: testify
- **UUID**: google/uuid

## 🚀 Quick Start

### Prerequisites

- Go 1.24 or higher
- Make

### Installation

```bash
# Clone the repository
git clone https://github.com/z9905080/go-clean-arch-of-echo-calendar.git
cd go-clean-arch-of-echo-calendar

# Install tools
make install-tools

# Download dependencies
make tidy

# Generate Wire code
make wire

# Build the application
make build
```

### Running the Application

```bash
# Run directly
make run

# Or run the binary
./bin/api

# Run on a different port
./bin/api --port 3000
./bin/api serve -p 3000
```

The server will start on `http://localhost:8080` by default.

## 📡 API Documentation

### Health Check

```bash
GET /health
```

**Response:**
```json
{
  "status": "ok"
}
```

### Create Event

```bash
POST /api/v1/events
Content-Type: application/json

{
  "title": "Team Meeting",
  "description": "Weekly team sync",
  "start_time": "2024-12-10T10:00:00Z",
  "end_time": "2024-12-10T11:00:00Z",
  "location": "Conference Room A"
}
```

**Response:** `201 Created`
```json
{
  "event": {
    "id": "uuid",
    "title": "Team Meeting",
    "description": "Weekly team sync",
    "start_time": "2024-12-10T10:00:00Z",
    "end_time": "2024-12-10T11:00:00Z",
    "location": "Conference Room A",
    "created_at": "2024-12-02T10:00:00Z",
    "updated_at": "2024-12-02T10:00:00Z"
  }
}
```

### Get Event

```bash
GET /api/v1/events/:id
```

**Response:** `200 OK`
```json
{
  "event": {
    "id": "uuid",
    "title": "Team Meeting",
    ...
  }
}
```

### List Events

```bash
GET /api/v1/events
```

**Response:** `200 OK`
```json
{
  "events": [
    {
      "id": "uuid",
      "title": "Team Meeting",
      ...
    }
  ]
}
```

### Update Event

```bash
PUT /api/v1/events/:id
Content-Type: application/json

{
  "title": "Updated Team Meeting",
  "description": "Updated description",
  "start_time": "2024-12-10T10:00:00Z",
  "end_time": "2024-12-10T11:00:00Z",
  "location": "Conference Room B"
}
```

**Response:** `200 OK`

### Delete Event

```bash
DELETE /api/v1/events/:id
```

**Response:** `200 OK`
```json
{
  "success": true
}
```

## 🧪 Testing

```bash
# Run all tests
make test

# Run tests with coverage
make test-cover

# Run E2E tests only
cd cmd/api && go test -v -run TestE2ETestSuite

# Run specific test
cd cmd/api && go test -v -run TestE2ETestSuite/TestEventCRUDFlow
```

### Test Coverage

- ✅ E2E tests for complete API flow
- ✅ CRUD operations
- ✅ Error handling
- ✅ Cache functionality
- ✅ Validation

## 📁 Project Structure

```
.
├── cmd/
│   └── api/
│       ├── main.go              # Entry point
│       ├── wire.go              # Wire configuration
│       ├── wire_gen.go          # Generated Wire code
│       ├── wire_provider.go     # Dependency providers
│       └── main_e2e_test.go     # E2E tests
├── internal/
│   └── api/
│       ├── domain/
│       │   ├── entity/          # Domain entities
│       │   ├── repository/      # Repository interfaces
│       │   └── service/         # Service interfaces
│       ├── repository/
│       │   ├── impl.go          # Repository implementation
│       │   └── cached_impl.go   # Cached repository decorator
│       ├── usecase/
│       │   ├── interface.go     # Use case interface
│       │   ├── dto.go           # Input/Output DTOs
│       │   └── usecase.go       # Use case implementation
│       └── handler/
│           ├── interface.go     # Handler interface
│           ├── impl.go          # Handler implementation
│           └── router.go        # Route setup
└── Makefile                     # Build commands
```

## 🔧 Development

### Available Make Commands

```bash
make help          # Show available commands
make run           # Run the application
make build         # Build the application
make test          # Run tests
make test-cover    # Run tests with coverage
make clean         # Clean build artifacts
make tidy          # Tidy go modules
make wire          # Generate wire code
make install-tools # Install required tools
make lint          # Run golangci-lint
```

### Adding a New Feature

1. Define entity in `internal/api/domain/entity/`
2. Define repository interface in `internal/api/domain/repository/`
3. Implement repository in `internal/api/repository/`
4. Define use case DTOs in `internal/api/usecase/dto.go`
5. Define use case interface in `internal/api/usecase/interface.go`
6. Implement use case in `internal/api/usecase/`
7. Define handler interface in `internal/api/handler/interface.go`
8. Implement handler in `internal/api/handler/impl.go`
9. Add routes in `internal/api/handler/router.go`
10. Update Wire providers in `cmd/api/wire_provider.go`
11. Regenerate Wire code: `make wire`
12. Write tests

## 📝 Coding Style

Please refer to [coding_style.md](./coding_style.md) for detailed coding conventions and best practices.

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License.

## 👥 Authors

- Shouting - [@z9905080](https://github.com/z9905080)

## 🙏 Acknowledgments

- Clean Architecture by Robert C. Martin
- Echo Framework
- Google Wire
- golang-lru
