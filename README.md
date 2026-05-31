# Policy Document Service

A resilient, high-performance Go microservice designed using **Domain-Driven Design (DDD)** and **Clean Architecture** principles. The service handles asynchronous policy document generation and notification dispatching using PostgreSQL and RabbitMQ.

## Architecture Overview

The project is structured to enforce a strict separation of concerns, ensuring the business logic remains pure and decoupled from infrastructure details.

* **Domain**: Pure business entities (`Policy`), value objects (`PolicyStatus`), and repository interfaces. It manages its own state machine transitions and enforces domain invariants.
* **Application**: Implements specific use cases (`CreatePolicyService` and `ConsumePolicyService`) and defines infrastructure ports (`EventBus`, `EventConsumer`).
* **Infrastructure**: Low-level technical implementations:
    * `db`: GORM models and PostgreSQL repository implementations.
    * `messaging`: RabbitMQ adapter handling topology setup, manual Ack/Nack management, and AMQP-to-Go-channel mapping.
* **Interface**: Presentation layer containing HTTP handlers and routing logic.
* **Pkg**: Shared utilities and helper functions (e.g., email validation).
* **Cmd**: Application entry points for the HTTP server and background worker.

---

## Prerequisites

* **Go**: 1.26.2
* **Docker & Docker Compose**: For spinning up PostgreSQL, RabbitMQ, and running database migrations.

---

## Getting Started & Developer Experience (DX)

The project includes a `Makefile` to streamline local development, infrastructure management, and database migrations.

### 1. Start Infrastructure Dependencies

Spin up PostgreSQL and RabbitMQ with the management plugin:

```bash
docker-compose up -d
```

### 2. Database Migrations

Manage your database schema using the embedded Docker-based migration tool:

```bash
# Run all pending up migrations
make migrate

# Rollback migrations (defaults to COUNT=1)
make migrate-down

# Create a new set of migration files
make create-migration NAME=your_migration_name
```

### 3. Running the Application Locally

You can run the HTTP API Server or the asynchronous background worker directly using Go shortcuts:

**Start the HTTP API Server:**

```bash
make run
```

**Start the RabbitMQ Consumer Worker:**

```bash
make run-worker
```

### 4. Running Tests

The project includes unit tests and infrastructure integration tests (PostgreSQL/RabbitMQ):

```bash
# Run all tests (Unit + Integration)
# Note: Requires Docker to be running for integration tests
make test

# Run only unit tests
make test-short
```

### 5. Mock Generation

The project uses `go.uber.org/mock` (gomock) for unit test isolation. If you modify any interfaces in the `domain` or `application` layers, you must regenerate the mocks:

```bash
# Install mockgen if not already present
go install go.uber.org/mock/mockgen@latest

# Regenerate all mocks
make generate-mocks
```

### 6. Production Build & Clean

```bash
# Build the production-ready binary under bin/cli
make build

# Clean up built binaries
make clean
```

*For a full list of available shortcuts, simply run:*

```bash
make help
```

---

## API Endpoints

### Create a Policy

* **URL:** `POST /api/v1/policies`
* **Headers:** `Content-Type: application/json`
* **Payload:**
```json
{
  "product_name": "Gadget Insurance Premium",
  "customer_email": "client@example.com",
  "coverage_duration_months": 12
}
```

* **Response (`202 Accepted`):**
```json
{
  "id": "c9a646d3-de61-462f-bc25-cb7849e8a712",
  "product_name": "Gadget Insurance Premium",
  "customer_email": "client@example.com",
  "coverage_duration_months": 12,
  "status": "PENDING"
}
```

---

## Key Technical Features Implemented

* **Explicit State Machine**: Entities control their state transitions (`PENDING` -> `PROCESSING` -> `GENERATED` -> `SENT`). Invalid transitions return domain-level errors.
* **Decoupled Messaging**: The asynchronous worker loops over a generic Go channel wrapper (`application.QueueMessage`), completely isolating the application layer from the underlying `amqp091` library.
* **Graceful Shutdown**: Both the HTTP Server and the RabbitMQ Worker listen to OS signals (`SIGINT`, `SIGTERM`) and leverage Go's `context.Context` to finish ongoing operations cleanly before exiting.
* **CLI Driven**: Built using `urfave/cli/v3`, providing a robust interface for both server and worker commands with environment variable support for configuration.
* **Structured Logging**: Uses Go's native `log/slog` for JSON-formatted, structured logging across all layers, ensuring high observability and easy integration with log aggregators.
* **Comprehensive Testing Suite**: Unit tests using `gomock` for isolated business logic validation and integration tests using `testcontainers-go` for real-world infrastructure verification.

---

## 🚀 Roadmap & Future Enhancements

The following features are planned for upcoming development phases:

### 1. Robust Idempotency Management (Technical Table Approach)

To safeguard the system against network timeouts and duplicate payloads, we will introduce a transport-level Idempotency layer.

* Introduce a specialized `idempotency_keys` infrastructure table using a composite unique key (`merchant_id`, `idempotency_key`).
* Implement an API Middleware that computes a request body hash (`request_hash`), locks in-flight operations, and caches final response bodies to guarantee strict deterministic behavior (RFC 9218) without invoking core domain logic on retries.
