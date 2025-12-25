# Setup Guide

Detailed guide for setting up and running the e-commerce backend API.

## Prerequisites

- **Go 1.21+**: [Download](https://golang.org/dl/)
- **Docker & Docker Compose**: [Download](https://www.docker.com/get-started)
- **PostgreSQL 15+** (or use Docker)
- **Redis 7+** (or use Docker)

## Step 1: Clone and Install Dependencies

```bash
# Clone the repository
git clone https://github.com/sonsonha/e-commerce-api-go.git
cd e-commerce-api-go

# Install Go dependencies
go mod download
```

## Step 2: Setup Environment Variables

```bash
# Copy .env.example to .env
cp .env.example .env

# Edit .env file with your configuration
# Default values work with Docker setup
```

## Step 3: Start Docker Services

```bash
# Start PostgreSQL and Redis
docker-compose up -d

# Or use Makefile
make docker-up

# Check services are running
docker-compose ps
```

## Step 4: Run Database Migrations

```bash
# Run migrations to create database tables
go run cmd/migrate/main.go

# Or use Makefile
make migrate
```

**Expected Output:**
```
Executed statement 1
Executed statement 2
...
Migration completed successfully!
```

## Step 5: Start Server

```bash
# Start the server
go run cmd/server/main.go

# Or use Makefile
make run
```

**Expected Output:**
```
Server starting on localhost:8080
```

## Step 6: Test API

Open another terminal and test the API:

```bash
# Health check
curl http://localhost:8080/health

# Register user
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123",
    "full_name": "Test User"
  }'
```

See [API_EXAMPLES.md](API_EXAMPLES.md) for more API examples.

## Quick Setup (All-in-one)

```bash
# Setup everything (Docker + Migrations)
make setup
```

## Troubleshooting

### Database Connection Error

```bash
# Check PostgreSQL is running
docker-compose ps

# View logs
docker-compose logs postgres

# Restart service
docker-compose restart postgres
```

### Redis Connection Error

```bash
# Check Redis is running
docker-compose ps

# View logs
docker-compose logs redis

# Test Redis connection
docker exec -it ecommerce_redis redis-cli ping
# Expected: PONG
```

### Migration Errors

```bash
# If migration fails, you may need to drop and recreate database
docker-compose down -v  # Remove volumes
docker-compose up -d    # Recreate
go run cmd/migrate/main.go
```

### Port Already in Use

If port 8080 is already in use:

1. Change `SERVER_PORT` in `.env`
2. Or kill the process using the port:
```bash
# macOS/Linux
lsof -ti:8080 | xargs kill -9
```

## Development Workflow

1. **Start services**: `make docker-up`
2. **Run migrations**: `make migrate`
3. **Start server**: `make run`
4. **Make changes**: Edit code
5. **Test**: Use curl or Postman
6. **Stop services**: `make docker-down`

## Project Structure

```
.
├── cmd/
│   ├── server/          # Main application entry point
│   └── migrate/         # Migration tool
├── internal/
│   ├── config/          # Configuration
│   ├── database/        # DB connection & migrations
│   ├── cache/           # Redis cache
│   ├── models/          # Domain models
│   ├── repositories/    # Data access
│   ├── services/        # Business logic
│   ├── handlers/        # HTTP handlers
│   ├── middleware/      # HTTP middleware
│   ├── utils/           # Utilities
│   └── errors/          # Custom errors
├── docker-compose.yml   # Docker services
├── Makefile            # Build commands
└── README.md           # Project documentation
```

## Next Steps

1. Review [API_EXAMPLES.md](API_EXAMPLES.md) to test the API
2. Explore the codebase to understand implementation details
3. Start building your e-commerce features

## Useful Commands

```bash
# Run tests
make test

# Run tests with coverage
make test-coverage

# View Docker logs
make docker-logs

# Clean build files
make clean
```
