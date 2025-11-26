# Golang Clean Architecture

![Go](https://img.shields.io/badge/Go-1.25-00ADD8?style=flat-square&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)
![Build](https://img.shields.io/badge/Build-Docker-2496ED?style=flat-square&logo=docker)

Clean Architecture implementation in Go dengan Fiber, GORM, Kafka, RabbitMQ, Redis, gRPC, dan PostgreSQL dengan streaming replication.

## 📋 Table of Contents

- [Features](#features)
- [Architecture](#architecture)
- [Project Structure](#project-structure)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Quick Start](#quick-start)
- [Configuration](#configuration)
- [API Endpoints](#api-endpoints)
- [Development](#development)
- [Docker Deployment](#docker-deployment)
- [Database](#database)
- [Messaging](#messaging)
- [Testing](#testing)
- [Contributing](#contributing)
- [License](#license)

## ✨ Features

### Core Features

- ✅ **Clean Architecture** - Separation of concerns dengan clear layers
- ✅ **RESTful API** - Built with Fiber framework
- ✅ **Swagger/OpenAPI** - Auto-generated API documentation
- ✅ **gRPC Support** - Modern RPC framework for inter-service communication
- ✅ **PostgreSQL** - With streaming replication & read replicas
- ✅ **golang-migrate** - Database migration tool
- ✅ **Redis Caching** - Distributed cache layer (optional)
- ✅ **Kafka Integration** - Event streaming & messaging (optional)
- ✅ **RabbitMQ** - Message queue for async processing (optional)
- ✅ **JWT Authentication** - Token-based authentication
- ✅ **Validation** - Input validation dengan playground validator
- ✅ **Logging** - Structured logging dengan Logrus
- ✅ **Configuration Management** - Environment-based config dengan Viper
- ✅ **Error Handling** - Comprehensive error handling
- ✅ **Health Checks** - Service health monitoring
- ✅ **Graceful Shutdown** - Clean service termination dengan goroutines & channels
- ✅ **Docker Support** - Multi-stage Dockerfile & docker-compose
- ✅ **Makefile Commands** - Easy development workflow

### Advanced Features

- 🔄 Goroutines management dengan WaitGroup & error channels
- 📊 Connection pooling & load balancing
- 🔐 Authentication middleware
- 🎯 Dependency injection
- 📝 Comprehensive testing
- 🚀 Production-ready configuration

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                      API Gateway Layer                       │
│  Fiber HTTP (3000)  │  gRPC Server (50051)                  │
└─────────────────────────────────────────────────────────────┘
                           │
┌─────────────────────────────────────────────────────────────┐
│                    Delivery Layer (HTTP/gRPC)               │
│  Controllers │ Middleware │ Routes │ Handlers              │
└─────────────────────────────────────────────────────────────┘
                           │
┌─────────────────────────────────────────────────────────────┐
│                      Use Case Layer                          │
│  Business Logic │ Validation │ Orchestration                │
└─────────────────────────────────────────────────────────────┘
                           │
┌─────────────────────────────────────────────────────────────┐
│                    Data & Gateway Layer                      │
│  Repository (DB) │ Messaging (Kafka/RabbitMQ) │ Cache       │
└─────────────────────────────────────────────────────────────┘
                           │
┌─────────────────────────────────────────────────────────────┐
│                      External Services                       │
│  PostgreSQL (PgBouncer LB) │ Redis │ Kafka │ RabbitMQ      │
└─────────────────────────────────────────────────────────────┘
```

### Layers Explanation

1. **Delivery Layer** - HTTP handlers, middleware, routes
2. **Use Case Layer** - Business logic & application rules
3. **Repository Layer** - Data access abstraction
4. **Entity Layer** - Domain models & business entities
5. **Gateway Layer** - External service integration (Kafka, RabbitMQ)

## 📁 Project Structure

```
golang-clean-architecture/
├── cmd/
│   ├── web/
│   │   ├── main.go                    # Application entry point
│   │   └── docs.go                    # Swagger annotations
│   └── worker/
│       └── main.go                    # Worker service
├── db/
│   └── migrations/                    # Database migration files (PostgreSQL)
│       ├── *_create_table_users.up.sql
│       ├── *_create_table_users.down.sql
│       ├── *_create_table_contacts.up.sql
│       ├── *_create_table_contacts.down.sql
│       ├── *_create_table_addresses.up.sql
│       └── *_create_table_addresses.down.sql
├── docs/                              # Generated Swagger documentation
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── internal/
│   ├── config/                        # Configuration setup
│   │   ├── app.go                     # Bootstrap configuration
│   │   ├── fiber.go                   # Fiber setup
│   │   ├── gorm.go                    # Database setup
│   │   ├── grpc.go                    # gRPC server setup
│   │   ├── kafka.go                   # Kafka configuration
│   │   ├── rabbitmq.go                # RabbitMQ configuration
│   │   ├── redis.go                   # Redis configuration
│   │   ├── logrus.go                  # Logger setup
│   │   ├── validator.go               # Validator setup
│   │   └── viper.go                   # Config file setup
│   ├── delivery/                      # Delivery layer
│   │   ├── http/
│   │   │   ├── user_controller.go
│   │   │   ├── contact_controller.go
│   │   │   ├── address_controller.go
│   │   │   ├── middleware/
│   │   │   │   └── auth_middleware.go
│   │   │   └── route/
│   │   │       └── route.go
│   │   └── messaging/
│   │       ├── consumer.go
│   │       ├── kafka_consumer_service.go
│   │       ├── rabbitmq_consumer_service.go
│   │       ├── user_consumer.go
│   │       ├── contact_consumer.go
│   │       ├── address_consumer.go
│   │       ├── producer.go
│   │       ├── user_producer.go
│   │       ├── contact_producer.go
│   │       └── address_producer.go
│   ├── entity/                        # Entity layer (domain models)
│   │   ├── user_entity.go
│   │   ├── contact_entity.go
│   │   └── address_entity.go
│   ├── model/                         # Data models
│   │   ├── user_model.go
│   │   ├── contact_model.go
│   │   ├── address_model.go
│   │   ├── user_event.go
│   │   ├── contact_event.go
│   │   ├── address_event.go
│   │   ├── auth.go
│   │   ├── event.go
│   │   ├── model.go
│   │   └── converter/
│   │       ├── user_converter.go
│   │       ├── contact_converter.go
│   │       └── address_converter.go
│   ├── repository/                    # Repository layer (data access)
│   │   ├── user_repository.go
│   │   ├── contact_repository.go
│   │   ├── address_repository.go
│   │   └── repository.go
│   └── usecase/                       # Use case layer (business logic)
│       ├── user_usecase.go
│       ├── contact_usecase.go
│       └── address_usecase.go
├── test/                              # Test files
│   ├── user_test.go
│   ├── contact_test.go
│   ├── address_test.go
│   ├── helper_test.go
│   ├── http-client.env.json           # HTTP client environment
│   ├── manual.http                    # Manual HTTP requests
│   └── init.go
├── scripts/                           # Helper scripts
│   ├── pgbouncer.ini                  # PgBouncer configuration
│   └── init-primary.sql               # Database initialization
├── Dockerfile                         # Multi-stage Docker build
├── docker-compose.yml                 # Docker Compose configuration
├── docker-compose.prod.yml            # Production override (optional)
├── .dockerignore                      # Docker ignore file
├── .env.example                       # Environment variables example
├── config.json                        # Application configuration
├── go.mod                             # Go module definition
├── go.sum                             # Go dependencies checksum
├── Makefile                           # Make commands
├── README.md                          # This file
├── DOCKER_SETUP.md                    # Docker setup guide
├── LICENSE.txt                        # License
└── architecture.excalidraw            # Architecture diagram
```

## 🔧 Prerequisites

### System Requirements

- **Go** 1.25 or higher
- **PostgreSQL** 16+ (optional, for local development)
- **Docker** 20.10+ (for containerized deployment)
- **Docker Compose** 2.0+ (for multi-service setup)
- **Make** (for running commands)

### Optional Services (included in Docker Compose)

- Redis 7+
- Kafka 7.5+
- RabbitMQ 3.12+
- Zookeeper (for Kafka)

## 📦 Installation

### Clone Repository

```bash
git clone https://github.com/khannedy/golang-clean-architecture.git
cd golang-clean-architecture
```

### Setup Environment Variables

```bash
cp .env.example .env
# Edit .env sesuai kebutuhan
```

### Install Go Dependencies

```bash
go mod download
go mod tidy
```

### Local Development Setup

```bash
# Option 1: Using Docker Compose (Recommended)
docker-compose up -d

# Option 2: Using Makefile
make docker-up
```

## 🚀 Quick Start

### Using Docker Compose (Recommended)

```bash
# Build dan start semua services
make docker-build
make docker-up

# Verify services running
docker-compose ps

# View logs
make docker-logs

# Test aplikasi
curl http://localhost:3000/health
```

### Local Development

```bash
# Start dependencies only
make dev-up

# Run application
go run ./cmd/web

# Application will be available at http://localhost:3000
```

### Database Migration

```bash
# Using migrate tool
migrate -path db/migrations -database "postgresql://user:password@localhost:5432/golang_clean_architecture" up

# Or using GORM (embedded in application startup)
```

## ⚙️ Configuration

### config.json Structure

```json
{
  "app": {
    "name": "golang-clean-architecture"
  },
  "web": {
    "prefork": false,
    "port": 3000
  },
  "log": {
    "level": 6
  },
  "database": {
    "username": "postgres",
    "password": "postgres",
    "host": "postgres-primary",
    "port": 5432,
    "name": "golang_clean_architecture",
    "pool": {
      "idle": 10,
      "max": 100,
      "lifetime": 300
    }
  },
  "kafka": {
    "bootstrap": { "servers": "localhost:9092" },
    "group": { "id": "golang-clean-architecture" },
    "auto": { "offset": { "reset": "earliest" } },
    "producer": { "enabled": false }
  },
  "rabbitmq": {
    "enabled": false,
    "user": "guest",
    "password": "guest",
    "host": "localhost",
    "port": 5672
  },
  "grpc": {
    "enabled": false,
    "port": 50051,
    "max": { "concurrent": { "streams": 100 } },
    "connection": { "timeout": "10s" }
  },
  "redis": {
    "enabled": false,
    "host": "localhost",
    "port": 6379,
    "db": 0,
    "max_retries": 3
  }
}
```

### Environment Variables

```bash
# Database
DB_USER=postgres
DB_PASSWORD=postgres
DB_HOST=postgres-primary
DB_PORT=5432
DB_NAME=golang_clean_architecture

# Redis
REDIS_HOST=redis
REDIS_PORT=6379

# Kafka
KAFKA_BOOTSTRAP_SERVERS=kafka:9092

# RabbitMQ
RABBITMQ_HOST=rabbitmq
RABBITMQ_PORT=5672
RABBITMQ_USER=guest
RABBITMQ_PASSWORD=guest

# Application
WEB_PORT=3000
LOG_LEVEL=6
```

## 🔌 API Endpoints

Full API documentation available at: **http://localhost:3000/swagger/index.html**

### User Management

```
POST   /api/users                      # Register new user
POST   /api/users/_login               # User login
GET    /api/users/_current             # Get current user (requires auth)
PATCH  /api/users/_current             # Update current user (requires auth)
DELETE /api/users/_current             # Logout (requires auth)
```

### Contact Management

```
POST   /api/contacts                   # Create contact (requires auth)
GET    /api/contacts                   # List contacts (requires auth)
GET    /api/contacts/:contactId        # Get contact detail (requires auth)
PUT    /api/contacts/:contactId        # Update contact (requires auth)
DELETE /api/contacts/:contactId        # Delete contact (requires auth)
```

### Address Management

```
POST   /api/contacts/:contactId/addresses                      # Create address (requires auth)
GET    /api/contacts/:contactId/addresses                      # List addresses (requires auth)
GET    /api/contacts/:contactId/addresses/:addressId           # Get address detail (requires auth)
PUT    /api/contacts/:contactId/addresses/:addressId           # Update address (requires auth)
DELETE /api/contacts/:contactId/addresses/:addressId           # Delete address (requires auth)
```

### Health Check

```
GET    /health                         # Application health status
```

## 🔄 Goroutines & Channel Management

### Graceful Shutdown Architecture

Aplikasi mengimplementasikan graceful shutdown dengan pattern goroutines dan error channels:

```go
// Error channel untuk menangkap error dari semua services
errChan := make(chan ServerError, 5)

// Signal channel untuk OS signals
sigChan := make(chan os.Signal, 1)
signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

// WaitGroup untuk menunggu semua goroutines
var wg sync.WaitGroup

// Start services dalam goroutines terpisah
wg.Add(1)
go func() {
    defer wg.Done()
    // Start Fiber HTTP server
}()

wg.Add(1)
go func() {
    defer wg.Done()
    // Start gRPC server
}()

wg.Add(1)
go func() {
    defer wg.Done()
    // Start Kafka consumer
}()

// Wait untuk signal atau error
select {
case err := <-errChan:
    log.Errorf("Error: %v", err)
case sig := <-sigChan:
    log.Infof("Signal received: %v", sig)
}

// Graceful shutdown dengan timeout
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

shutdownWg := sync.WaitGroup{}
// Shutdown all services...
shutdownWg.Wait()
```

### Benefits

- ✅ Non-blocking service startup
- ✅ Parallel service execution
- ✅ Centralized error handling
- ✅ Clean shutdown with timeout
- ✅ Resource cleanup guarantee

## 🗄️ Database

### PostgreSQL Setup

**Primary Server** (write operations)

```
Host: postgres-primary
Port: 5432
Docker: postgres-primary:5432
```

**Read Replicas** (read-only operations)

```
Replica 1: localhost:5433
Replica 2: localhost:5434
```

### Connection Pooling (PgBouncer)

- **Pool Mode**: Transaction pooling
- **Max Connections**: 1000
- **Pool Size**: 25
- **Min Pool Size**: 10
- **Reserve Pool**: 5

### Migrations

```bash
# Run all migrations
make migrate

# Create new migration
make migrate-create

# Rollback migrations
make migrate-down

# Check migration status
make migrate-version

# Force migration version (for dirty state)
make migrate-force
```

## 📨 Messaging

### Kafka Integration

**Topics:**

- `user-topic` - User events
- `contact-topic` - Contact events
- `address-topic` - Address events

**Consumer Groups:**

- `golang-clean-architecture` - Main consumer group

**Usage:**

```go
// Kafka is optional and can be enabled in config
// Enable in config.json: kafka.producer.enabled = true
```

### RabbitMQ Integration

**Queues:**

- `user-queue` - User events queue
- `contact-queue` - Contact events queue
- `address-queue` - Address events queue

**Usage:**

```go
// RabbitMQ is optional and can be enabled in config
// Enable in config.json: rabbitmq.enabled = true
```

### Redis Caching

```go
// Redis is optional and can be enabled in config
// Enable in config.json: redis.enabled = true
// Use cases: caching, session storage, rate limiting
```

## 🧪 Testing

```bash
# Run all tests
make test

# Run tests with coverage
go test -v -cover ./...

# Run specific test file
go test -v ./internal/usecase -run TestUserUseCase
```

## 🐳 Docker Deployment

### Build Docker Image

```bash
# Using make
make docker-build

# Using docker directly
docker build -t golang-clean-architecture:latest .
```

### Run with Docker Compose

```bash
# Start all services
make docker-up

# Stop all services
make docker-down

# View logs
make docker-logs

# Clean up volumes
make docker-clean

# Rebuild everything
make rebuild
```

### Production Deployment

```bash
# With environment-specific overrides
docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d

# Monitor
docker-compose ps
docker stats
```

## 🛠️ Development

### Makefile Commands

```bash
# Image building
make docker-build              # Build Docker image

# Container lifecycle
make docker-up                 # Start services
make docker-down               # Stop services
make docker-logs               # View logs
make docker-clean              # Remove containers & volumes
make rebuild                   # Clean rebuild

# Service logs
make app-logs                  # App logs
make db-logs                   # Database logs
make redis-logs                # Redis logs
make kafka-logs                # Kafka logs

# Utilities
make db-shell                  # Connect to database
make redis-cli                 # Connect to Redis
make kafka-topics              # List Kafka topics

# Development
make dev-up                    # Start dev dependencies
make test                      # Run tests
make build                     # Build Go binary
make run                       # Build and run locally
```

### Code Structure Best Practices

1. **Use Cases** - Contain business logic
2. **Repositories** - Abstract data access
3. **Entities** - Pure domain models
4. **Controllers** - Handle HTTP requests
5. **Middleware** - Cross-cutting concerns
6. **Models** - Request/response structures

### Adding New Feature

1. Create entity in `internal/entity/`
2. Create model in `internal/model/`
3. Create repository in `internal/repository/`
4. Create use case in `internal/usecase/`
5. Create controller in `internal/delivery/http/`
6. Create routes in `internal/delivery/http/route/`
7. Create database migration in `db/migrations/`

## 📝 API Examples

### User Creation

```bash
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com"
  }'
```

### Get User

```bash
curl http://localhost:3000/users/1
```

### Update User

```bash
curl -X PUT http://localhost:3000/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane Doe",
    "email": "jane@example.com"
  }'
```

### Delete User

```bash
curl -X DELETE http://localhost:3000/users/1
```

## 🔒 Security Considerations

- ✅ Non-root Docker user execution
- ✅ Input validation with playground validator
- ✅ Authentication middleware
- ✅ CORS configuration available
- ⚠️ TODO: Implement JWT authentication
- ⚠️ TODO: Add rate limiting
- ⚠️ TODO: Enable HTTPS/TLS
- ⚠️ TODO: Database encryption

## 📊 Monitoring

### Health Checks

```bash
# Application health
curl http://localhost:3000/health

# PostgreSQL health
docker-compose exec pgbouncer pg_isready

# Redis health
docker-compose exec redis redis-cli ping

# Kafka health
docker-compose exec kafka kafka-broker-api-versions.sh --bootstrap-server localhost:9092
```

### Logging

Aplikasi menggunakan Logrus dengan level:

- 0: Panic
- 1: Fatal
- 2: Error
- 3: Warn
- 4: Info
- 5: Debug
- 6: Trace

## 🤝 Contributing

1. Fork the repository
2. Create feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the LICENSE.txt file for details.

## 🔗 Resources

- [Go Documentation](https://golang.org/doc/)
- [Fiber Framework](https://docs.gofiber.io/)
- [GORM Documentation](https://gorm.io/)
- [Docker Documentation](https://docs.docker.com/)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)
- [Kafka Documentation](https://kafka.apache.org/documentation/)
- [RabbitMQ Documentation](https://www.rabbitmq.com/documentation.html)
- [Redis Documentation](https://redis.io/docs/)
- [gRPC Go Guide](https://grpc.io/docs/languages/go/)

## 📞 Support

For issues, questions, or suggestions, please open an issue on GitHub.

---

Made with ❤️ by [Rangga](https://github.com/ranggakrisnaa)
