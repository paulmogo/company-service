# Company Management Microservice

A production-ready microservice for managing companies, built with Go. This service provides a complete REST API with JWT authentication, PostgreSQL database, Kafka event streaming, and comprehensive testing.

## Features

- **CRUD Operations**: Create, Read, Update (Patch), and Delete companies
- **JWT Authentication**: Secure endpoints with JWT token-based authentication
- **Event Streaming**: Kafka integration for publishing mutation events (create, update, delete)
- **PostgreSQL Database**: Robust ACID-compliant data storage with migrations
- **Docker Support**: Fully containerized application with Docker and Docker Compose
- **Integration Tests**: Comprehensive test suite for API endpoints
- **Code Quality**: golangci-lint configuration for maintaining code standards
- **Clean Architecture**: Separation of concerns with layers (domain, repository, service, handler)

## Tech Stack

- **Go 1.21+**: Programming language
- **Gin**: HTTP web framework
- **PostgreSQL 15**: Relational database
- **Kafka**: Event streaming platform
- **JWT**: Authentication tokens
- **Docker & Docker Compose**: Containerization
- **golangci-lint**: Code linting
- **Testify**: Testing framework

## Project Structure

```
.
├── cmd/
│   └── server/              # Application entry point
│       └── main.go
├── internal/
│   ├── config/              # Configuration management
│   ├── database/            # Database connection and migrations
│   ├── domain/              # Domain models and interfaces
│   ├── events/              # Kafka event producer
│   ├── handler/             # HTTP handlers
│   ├── middleware/          # Authentication and logging middleware
│   ├── repository/          # Data access layer
│   └── service/             # Business logic layer
├── tests/
│   └── integration/         # Integration tests
├── migrations/              # SQL migrations
├── config/                  # Configuration files
│   └── config.yaml
├── docker-compose.yml       # Docker Compose configuration
├── Dockerfile               # Multi-stage Docker build
├── Makefile                 # Build and run commands
├── .golangci.yml            # Linter configuration
└── README.md
```

## Company Entity

Each company has the following attributes:

- **ID** (UUID): Unique identifier - required
- **Name** (string, max 15 chars): Company name - required, unique
- **Description** (string, max 3000 chars): Company description - optional
- **AmountOfEmployees** (int): Number of employees - required, non-negative
- **Registered** (bool): Registration status - required
- **Type** (enum): Company type - required
  - Corporations
  - NonProfit
  - Cooperative
  - Sole Proprietorship
- **CreatedAt** (timestamp): Creation timestamp
- **UpdatedAt** (timestamp): Last update timestamp

## Prerequisites

- **Go 1.21+**: [Install Go](https://golang.org/doc/install)
- **Docker & Docker Compose**: [Install Docker](https://docs.docker.com/get-docker/)
- **Make**: Build tool (usually pre-installed on Linux/Mac)

## Quick Start

### 1. Clone the Repository

```bash
git clone <repository-url>
cd xm-go-assignment
```

### 2. Start with Docker Compose (Recommended)

This will start PostgreSQL, Kafka, Zookeeper, and the application:

```bash
docker-compose up -d
```

The service will be available at `http://localhost:8080`

### 3. Run Locally (Development)

**Start dependencies (PostgreSQL and Kafka):**

```bash
docker-compose up -d postgres kafka zookeeper
```

**Run the application:**

```bash
make run
```

Or manually:

```bash
go run cmd/server/main.go
```

## Configuration

Configuration is managed via `config/config.yaml`. You can override settings using environment variables:

```yaml
server:
  port: 8080
  read_timeout: 10s
  write_timeout: 10s
  shutdown_timeout: 5s

database:
  host: localhost
  port: 5432
  user: postgres
  password: postgres
  dbname: company_db
  sslmode: disable

jwt:
  secret: "your-secret-key-change-this-in-production"
  expiration: 24h

kafka:
  brokers:
    - localhost:9092
  topic: company.events
  enabled: true
```

### Environment Variables

Override configuration using environment variables:

- `DATABASE_HOST`: Database host
- `DATABASE_PORT`: Database port
- `DATABASE_USER`: Database user
- `DATABASE_PASSWORD`: Database password
- `DATABASE_DBNAME`: Database name
- `KAFKA_BROKERS`: Kafka broker addresses

## API Endpoints

### Authentication

#### Login

Get a JWT token for accessing protected endpoints.

```bash
POST /auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs..."
}
```

### Company Operations

All company endpoints require authentication via Bearer token in the Authorization header.

#### Create Company

```bash
POST /api/v1/companies
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "TechCorp",
  "description": "A technology company",
  "amount_of_employees": 150,
  "registered": true,
  "type": "Corporations"
}
```

**Response:** `201 Created`
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "TechCorp",
  "description": "A technology company",
  "amount_of_employees": 150,
  "registered": true,
  "type": "Corporations",
  "created_at": "2024-01-01T12:00:00Z",
  "updated_at": "2024-01-01T12:00:00Z"
}
```

#### Get Company

```bash
GET /api/v1/companies/{id}
Authorization: Bearer <token>
```

**Response:** `200 OK`

#### Patch Company

Update company with partial data:

```bash
PATCH /api/v1/companies/{id}
Authorization: Bearer <token>
Content-Type: application/json

{
  "amount_of_employees": 200,
  "registered": true
}
```

**Response:** `200 OK`

#### Delete Company

```bash
DELETE /api/v1/companies/{id}
Authorization: Bearer <token>
```

**Response:** `204 No Content`

### Health Check

```bash
GET /health
```

**Response:** `200 OK`
```json
{
  "status": "healthy"
}
```

## Development

### Available Make Commands

```bash
make help              # Display all available commands
make build             # Build the application
make run               # Run the application
make test              # Run unit tests
make integration-test  # Run integration tests
make lint              # Run golangci-lint
make fmt               # Format code
make vet               # Run go vet
make tidy              # Tidy dependencies
make clean             # Clean build artifacts
make docker-build      # Build Docker image
make docker-up         # Start all services
make docker-down       # Stop all services
make docker-logs       # Show logs
make setup             # Setup development environment
make all               # Run all checks and build
```

### Running Tests

**Unit tests:**

```bash
make test
```

**Integration tests:**

```bash
make integration-test
```

**With coverage:**

```bash
go test -v -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Code Quality

**Run linter:**

```bash
make lint
```

**Format code:**

```bash
make fmt
```

**Run all checks:**

```bash
make all
```

## Event Streaming

The service publishes events to Kafka for all mutation operations:

### Event Types

- `company.created`: Published when a company is created
- `company.updated`: Published when a company is updated
- `company.deleted`: Published when a company is deleted

### Event Schema

```json
{
  "id": "event-uuid",
  "type": "company.created",
  "company_id": "company-uuid",
  "company": {
    "id": "company-uuid",
    "name": "TechCorp",
    "description": "A technology company",
    "amount_of_employees": 150,
    "registered": true,
    "type": "Corporations",
    "created_at": "2024-01-01T12:00:00Z",
    "updated_at": "2024-01-01T12:00:00Z"
  },
  "timestamp": "2024-01-01T12:00:00Z",
  "user_id": "user@example.com"
}
```

### Consuming Events

To consume events from Kafka:

```bash
docker exec -it company-kafka kafka-console-consumer \
  --bootstrap-server localhost:9092 \
  --topic company.events \
  --from-beginning
```

## Production Deployment

### Docker Deployment

**Build production image:**

```bash
docker build -t company-service:latest .
```

**Run with docker-compose:**

```bash
docker-compose up -d
```

### Configuration for Production

1. **Change JWT Secret**: Update `jwt.secret` in config.yaml or use environment variable
2. **Use Secure Database**: Update database credentials
3. **Enable TLS**: Configure TLS for database and Kafka connections
4. **Set Proper Timeouts**: Adjust server timeouts based on your requirements
5. **Configure Logging**: Set appropriate log levels
6. **Resource Limits**: Configure resource limits in docker-compose.yml

### Security Considerations

- Store secrets in environment variables or secret management systems (e.g., HashiCorp Vault, AWS Secrets Manager)
- Use strong JWT secrets (minimum 32 characters)
- Enable TLS/SSL for all connections in production
- Implement rate limiting
- Use HTTPS for API endpoints
- Keep dependencies up to date
- Regular security audits

## Database Migrations

The application automatically runs migrations on startup. For manual migration management:

**SQL migrations** are located in `migrations/`:
- `001_create_companies_table.up.sql`: Create tables
- `001_create_companies_table.down.sql`: Rollback

## Troubleshooting

### Database Connection Issues

```bash
# Check if PostgreSQL is running
docker-compose ps

# View PostgreSQL logs
docker-compose logs postgres

# Verify connection
docker exec -it company-postgres psql -U postgres -d company_db
```

### Kafka Issues

```bash
# Check Kafka status
docker-compose logs kafka

# List topics
docker exec -it company-kafka kafka-topics --list --bootstrap-server localhost:9092
```

### Application Logs

```bash
# View application logs
docker-compose logs -f app
```

