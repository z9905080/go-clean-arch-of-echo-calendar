# Code Structure

## package requirements
- go 1.25
- wire 


## Command
```bash
go run cmd/api/main.go
```

## Codebase
```
.
├── cmd/
│   └── api/
│       ├── wire.go
|       ├── wire_gen.go
|       ├── wire_provider.go
│       └── main.go
├── internal/
│   ├── api/
│       └── domain/
│           ├── entity/
│           │   ├── entity.go
│           │   └── entity_test.go
│           ├── repository
│           │   ├── repository.go
│           │   └── repository_test.go
│           ├── service/
│           │   ├── service.go
│           │   └── service_test.go
│       └── repository/
│           ├── impl.go
│       └── usecase/
│           ├── impl.go
│           ├── interface.go
│           └── usecase.go
│       └── handler/
│           ├── impl.go
│           ├── interface.go
│           └── handler.go
└── pkg/
    └── utils/
        └── logger.go
        └── validator.go
```

## internal/api/domain/entity
```
.
├── entity.go // entity model
└── entity_test.go
```

## internal/api/domain/repository
```
.
├── repository.go // repository interface
└── repository_test.go
```

## internal/api/domain/service
```
.
├── service.go // service interface
└── service_test.go
```

## internal/api/usecase
```
.
├── usecase.go // usecase implementation
└── usecase_test.go
```

## internal/api/handler
```
.
├── handler.go // handler implementation of echo framework
└── handler_test.go
```

## internal/api/repository
```
.
├── impl.go // repository implementation

```
