# MBG Inventory Management System

**Makanan Bergizi Gratis (Free Nutritious Food) Inventory Management Backend**

A comprehensive inventory management system built with Go, designed to manage the distribution of nutritious meals from the Indonesian government's MBG program. The system tracks inventory, suppliers, distribution to schools, employees, schedules, and provides complete accounting and financial reporting.

## 🏗️ Architecture

This project follows **Clean Architecture** principles with **Domain-Driven Design (DDD)** patterns:

- **Clean separation of concerns** across layers
- **Repository Pattern** for data access abstraction
- **Service Pattern** for business logic
- **Dependency Injection** for loose coupling
- **Dual API Interface**:
  - **Fiber REST API** for web/mobile clients (HTTP/JSON)
  - **gRPC** for inter-service communication
- **JWT-based authentication** with middleware
- **Redis caching** for performance optimization
- **Dynamic database support** (MySQL/PostgreSQL)

## 🎯 Key Features

### Core Functionality
- ✅ **Multi-branch inventory management** with hierarchical support
- ✅ **Supplier and procurement management**
- ✅ **Distribution tracking** to schools
- ✅ **Employee management** with role-based access control
- ✅ **Schedule management** for employees and distributions
- ✅ **Complete accounting system** (journal entries, general ledger)
- ✅ **Financial reporting** (cash flow, monthly reports)

### Technical Features
- ✅ **JWT authentication** with access and refresh tokens
- ✅ **gRPC services** with authentication middleware
- ✅ **Redis caching** with automatic invalidation
- ✅ **Database migrations** with versioning
- ✅ **Health checks** for all services
- ✅ **Comprehensive error handling**
- ✅ **Structured logging**
- ✅ **Unit and integration testing support**

## 📁 Project Structure

```
mbg-project/
├── cmd/                      # Application entry points
│   ├── api-gateway/         # Main gRPC gateway
│   └── migrate/             # Migration CLI tool
├── internal/                # Private application code
│   ├── config/             # Configuration management
│   ├── common/             # Common utilities (errors, responses)
│   ├── domain/             # Domain models and entities
│   ├── repository/         # Data access layer
│   ├── service/            # Business logic
│   ├── middleware/         # gRPC middleware (auth, logging)
│   └── grpc/               # gRPC handlers
├── pkg/                     # Public reusable packages
│   ├── database/           # Database connection
│   ├── cache/              # Redis client
│   ├── jwt/                # JWT utilities
│   ├── logger/             # Logging
│   ├── grpcserver/         # gRPC server wrapper
│   └── migration/          # Migration system
├── proto/                   # Protocol buffer definitions
├── migrations/              # Database migrations
│   ├── mysql/              # MySQL migrations
│   └── postgres/           # PostgreSQL migrations
├── docker-compose.yml       # Development environment
├── Makefile                # Build automation
└── go.mod                  # Go module definition
```

## 🚀 Getting Started

### Prerequisites

- **Go 1.23+**
- **Docker & Docker Compose** (for development)
- **Protocol Buffers Compiler** (protoc)
- **Make** (optional, for build automation)

### Installation

1. **Clone the repository**
   ```bash
   cd /Users/faizalnurrozi/Documents/RESEARCH/Golang/mbg-project
   ```

2. **Install Go dependencies**
   ```bash
   make deps
   ```

3. **Install development tools** (protoc plugins, linter)
   ```bash
   make install-tools
   ```

4. **Start development environment**
   ```bash
   make docker-up
   ```

   This starts:
   - PostgreSQL (port 5432)
   - MySQL (port 3306)
   - Redis (port 6379)
   - Redis Commander web UI (port 8081)

5. **Copy environment configuration**
   ```bash
   cp .env.example .env
   ```

   Edit `.env` to configure your database preference (MySQL or PostgreSQL)

6. **Run database migrations**
   ```bash
   make migrate-up
   ```

### Running the Application

**Option 1: REST API (Recommended for web/mobile clients)**
```bash
make run-rest
# Or directly: go run cmd/rest-api/main.go
```
The REST API will start on port `8080` (configurable via `.env`)

**Option 2: gRPC Server (For service-to-service communication)**
```bash
make run-grpc
# Or directly: go run cmd/api-gateway/main.go
```
The gRPC server will start on port `50051` (configurable via `.env`)

## 🔧 Configuration

Configuration is managed via environment variables. See `.env.example` for all available options:

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_DRIVER` | Database driver (`mysql` or `postgres`) | `postgres` |
| `DB_HOST` | Database host | `localhost` |
| `DB_PORT` | Database port | `5432` |
| `REDIS_HOST` | Redis host | `localhost` |
| `JWT_SECRET` | JWT signing secret | - |
| `GRPC_PORT` | gRPC server port | `50051` |

## 🧪 Testing

### Run all tests
```bash
make test
```

### Run unit tests only
```bash
make test-unit
```

### Run integration tests
```bash
make test-integration
```

### Generate coverage report
```bash
make coverage
```

## 🗄️ Database Migrations

### Run migrations
```bash
make migrate-up
```

### Rollback last migration
```bash
make migrate-down
```

### Check migration status
```bash
make migrate-status
```

## 📝 Domain Models

### 1. User & Authentication
- User management with role-based access
- JWT token generation and validation
- Refresh token support

### 2. Branch Management
- Hierarchical branch structure
- Branch assignment for users

### 3. Inventory Management
- Items and categories
- Stock tracking per branch
- Stock movements (in/out/adjustment)
- Low stock alerts
- Redis caching for frequently accessed items

### 4. Source Management
- Supplier information
- Procurement orders
- Order tracking

### 5. Distribution
- School registry
- Distribution scheduling
- Delivery tracking
- Actual vs planned quantity tracking

### 6. Employee Management
- Employee profiles
- Position and branch assignment
- User account linking

### 7. Schedule Management
- Employee shift scheduling
- Distribution schedules
- Conflict detection

### 8. Accounting & Financial Reports
- Chart of accounts
- Journal entries (double-entry bookkeeping)
- General ledger
- Cash flow statements
- Monthly financial reports

## 🔐 Security

- **JWT-based authentication** with separate access and refresh tokens
- **Password hashing** using bcrypt
- **Role-based access control** (RBAC)
- **gRPC authentication middleware**
- **Token blacklisting** support via Redis
- **SQL injection protection** via parameterized queries (GORM)

## 🛠️ Development Tools

### Build commands
```bash
make build        # Build binaries
make clean        # Clean build artifacts
make fmt          # Format code
make vet          # Run go vet
make lint         # Run golangci-lint
```

### Docker commands
```bash
make docker-up    # Start containers
make docker-down  # Stop containers
```

## 📊 Monitoring & Health Checks

All services expose health check endpoints via gRPC health protocol:

```bash
grpcurl -plaintext localhost:50051 grpc.health.v1.Health/Check
```

## 🤝 Contributing

This project follows KISS (Keep It Simple, Stupid) principles:

- Write clean, readable code
- Keep functions small and focused
- Use meaningful variable names
- Write tests for all business logic
- Document complex algorithms
- Follow Go best practices

## 📄 License

This project is part of the Indonesian government's MBG (Makanan Bergizi Gratis) program.

## 🙏 Acknowledgments

Built to support President Prabowo's initiative for providing free nutritious meals to schools across Indonesia.

---

**Built with ❤️ using Go, gRPC, and Clean Architecture**
