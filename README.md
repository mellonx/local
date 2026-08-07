# Golang Gin TDD Web Scaffold

A production-ready Golang web application scaffold using Gin framework, following TDD best practices with JWT authentication.

## Features

- **JWT Authentication**: Secure token-based authentication with configurable secret and expiration
- **User Management**: Registration and login endpoints with bcrypt password hashing
- **Database**: MySQL/GORM integration with auto-migration
- **Redis**: Redis client setup for caching
- **Configuration**: YAML-based configuration management
- **TDD**: Comprehensive unit tests for all layers (JWT, service, handler)

## Project Structure

```
.
├── cmd/server/          # Application entry point
├── internal/
│   ├── handler/         # HTTP handlers (Gin)
│   ├── model/           # Data models
│   ├── repository/      # Data access layer
│   └── service/         # Business logic
├── pkg/
│   ├── config/          # Configuration loading
│   └── jwt/             # JWT signing and verification
└── config.yaml          # Configuration file
```

## JWT Implementation

The login interface returns a JWT token containing:
- **User ID**: Unique user identifier
- **Username**: User's username
- **Expiration**: Token expiration time (configurable via `config.yaml`)

The JWT secret is loaded from configuration (`jwt.secret` in `config.yaml`).

### JWT Package

Located in `pkg/jwt/`, provides:
- `Generate(userID, username)`: Signs a JWT with HS256
- `Parse(token)`: Validates signature and expiration, returns claims

Full test coverage in `pkg/jwt/jwt_test.go`.

## API Endpoints

### POST /api/register
Register a new user.

**Request:**
```json
{
  "username": "alice",
  "password": "secret123"
}
```

**Response:** `201 Created`

### POST /api/login
Login and receive a JWT.

**Request:**
```json
{
  "username": "alice",
  "password": "secret123"
}
```

**Response:** `200 OK`
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

## Configuration

Edit `config.yaml`:

```yaml
server:
  port: 8080

jwt:
  secret: "your-secret-key-change-this-in-production"
  expiration: 24h

database:
  host: localhost
  port: 3306
  username: root
  password: password
  dbname: scaffold_db

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
```

## Running Tests

```bash
go test ./...
```

All tests include:
- JWT signing and verification
- Service layer logic (register, login, password hashing)
- HTTP handler integration tests

## Running the Server

```bash
go run cmd/server/main.go
```

The server starts on the configured port (default: 8080).

## Dependencies

- **gin-gonic/gin**: Web framework
- **golang-jwt/jwt**: JWT implementation
- **gorm.io/gorm**: ORM
- **go-redis/redis**: Redis client
- **spf13/viper**: Configuration
- **golang.org/x/crypto**: bcrypt password hashing
- **stretchr/testify**: Testing utilities
