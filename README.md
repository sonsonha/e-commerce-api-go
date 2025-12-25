# E-Commerce Backend API

A production-ready e-commerce backend API built with Go, featuring user authentication, product management, and order processing.

## Features

- **User Authentication & Authorization**
  - JWT-based authentication with access and refresh tokens
  - Role-based access control (user/admin)
  - Secure password hashing with bcrypt

- **Product Management**
  - Full CRUD operations for products
  - Advanced filtering, sorting, and pagination
  - Redis caching for improved performance
  - Product sales leaderboard

- **Order Processing**
  - Transaction-based order creation
  - Real-time inventory management
  - Order status tracking
  - Asynchronous order processing

- **Performance & Scalability**
  - PostgreSQL with optimized indexes
  - Redis caching layer
  - Connection pooling
  - Graceful shutdown

## Tech Stack

- **Language**: Go 1.21+
- **Framework**: Gin
- **Database**: PostgreSQL 15+
- **Cache**: Redis 7+
- **Authentication**: JWT

## Quick Start

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- PostgreSQL 15+ (or use Docker)
- Redis 7+ (or use Docker)

### Installation

1. **Clone the repository:**
```bash
git clone https://github.com/sonsonha/e-commerce-api-go.git
cd e-commerce-api-go
```

2. **Install dependencies:**
```bash
go mod download
```

3. **Start services:**
```bash
docker-compose up -d
```

4. **Configure environment:**
```bash
cp .env.example .env
# Edit .env with your configuration
```

5. **Run migrations:**
```bash
go run cmd/migrate/main.go
```

6. **Start the server:**
```bash
go run cmd/server/main.go
```

The server will be available at `http://localhost:8080`

## Project Structure

```
.
├── cmd/
│   ├── server/          # Application entry point
│   └── migrate/         # Database migration tool
├── internal/
│   ├── config/          # Configuration management
│   ├── database/        # Database connection & migrations
│   ├── cache/           # Redis cache layer
│   ├── models/          # Domain models
│   ├── repositories/    # Data access layer
│   ├── services/        # Business logic layer
│   ├── handlers/        # HTTP handlers
│   ├── middleware/      # HTTP middleware
│   ├── utils/           # Utilities (JWT, validation, etc.)
│   └── errors/          # Custom error types
├── docker-compose.yml
├── Makefile
└── README.md
```

## API Endpoints

### Authentication
- `POST /api/v1/auth/register` - Register new user
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/refresh` - Refresh access token
- `GET /api/v1/auth/me` - Get current user info

### Products
- `GET /api/v1/products` - List products (with pagination, filtering, sorting)
- `GET /api/v1/products/:id` - Get product details
- `POST /api/v1/products` - Create product (Admin only)
- `PUT /api/v1/products/:id` - Update product (Admin only)
- `DELETE /api/v1/products/:id` - Delete product (Admin only)
- `GET /api/v1/products/top` - Get top selling products

### Orders
- `GET /api/v1/orders` - List user orders
- `GET /api/v1/orders/:id` - Get order details
- `POST /api/v1/orders` - Create new order
- `PATCH /api/v1/orders/:id/status` - Update order status

See [API_EXAMPLES.md](API_EXAMPLES.md) for detailed API documentation.

## Development

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/services -v
```

### Using Makefile

```bash
make setup        # Start Docker services and run migrations
make run          # Start the server
make migrate      # Run database migrations
make test         # Run tests
make docker-up    # Start Docker services
make docker-down  # Stop Docker services
```

## Architecture

The project follows a clean architecture pattern with clear separation of concerns:

- **Handlers**: Handle HTTP requests and responses
- **Services**: Contain business logic
- **Repositories**: Handle data access
- **Models**: Domain entities

## Database

The application uses PostgreSQL with:
- Optimized indexes for query performance
- Foreign key constraints for data integrity
- Transactions for atomic operations
- Prepared statements for SQL injection prevention

## Caching

Redis is used for:
- Product detail caching (5-minute TTL)
- Product sales leaderboard (Sorted Sets)
- Session management

## Security

- JWT-based authentication
- Password hashing with bcrypt
- SQL injection prevention
- Input validation
- Role-based access control

## License

MIT

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
