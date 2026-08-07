# Gin TDD Scaffold

A production-oriented **Golang + Gin** web scaffold built for **test-driven development (TDD)**. It ships with a layered architecture, MySQL (GORM) and Redis integration, and a fully tested **register / login** example.

## Why this layout supports TDD

The service layer depends on **interfaces** (`repository.UserRepository`, `cache.Cache`), never on concrete MySQL/Redis clients. Each interface has two implementations:

| Interface | Production | Tests / local |
|-----------|------------|---------------|
| `UserRepository` | GORM + MySQL | in-memory map |
| `Cache` | Redis | in-memory map |

Because of this, **the entire business logic and HTTP layer is unit-tested without a running database or Redis** — tests are fast, deterministic, and CI-friendly.

## Project structure

```
gin-tdd-scaffold/
├── cmd/server/          # main entry point (wires MySQL + Redis + HTTP)
├── config/              # env-based configuration
├── internal/
│   ├── app/             # router wiring
│   ├── model/           # domain entities (User)
│   ├── repository/      # UserRepository interface + GORM & in-memory impls
│   ├── cache/           # Cache interface + Redis & in-memory impls
│   ├── service/         # business logic (AuthService) + unit tests
│   ├── handler/         # Gin HTTP handlers + httptest integration tests
│   ├── middleware/      # JWT auth middleware
│   └── pkg/
│       ├── hash/        # bcrypt password hashing
│       ├── token/       # JWT issue/verify
│       └── response/    # standard JSON envelope
├── Dockerfile
├── docker-compose.yml   # MySQL + Redis + app
├── Makefile
└── .env.example
```

## Quick start

### Run tests (no DB/Redis needed)

```bash
make test          # all tests with race detector + coverage
make test-unit     # service + handler layers only
```

### Run the full stack

```bash
cp .env.example .env
make docker-up     # starts MySQL, Redis, and the app
```

Or run locally against your own MySQL/Redis:

```bash
make run
```

## API

| Method | Path | Auth | Body | Description |
|--------|------|------|------|-------------|
| POST | `/api/v1/auth/register` | – | `{username,email,password}` | Create account, returns JWT |
| POST | `/api/v1/auth/login` | – | `{username,password}` | Authenticate, returns JWT |
| GET | `/api/v1/me` | Bearer | – | Protected example route |

### Example

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","email":"alice@example.com","password":"secret123"}'

curl -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"secret123"}'

curl http://localhost:8080/api/v1/me \
  -H 'Authorization: Bearer <token-from-login>'
```

Response envelope:

```json
{ "code": 0, "message": "ok", "data": { "id": 1, "username": "alice", "email": "alice@example.com", "token": "..." } }
```

## Security notes

- Passwords are stored as **bcrypt** hashes and never serialized (`json:"-"`).
- Auth is stateless via **JWT (HS256)**; set a strong `JWT_SECRET` in production.
- Input is validated at both the binding layer (Gin `binding` tags) and the service layer.
- The `/api/v1/me` route is protected — the `Auth` middleware rejects missing/invalid tokens with `401`.

## TDD workflow

1. Write a failing test in `internal/service/*_test.go` describing the desired behavior.
2. Implement the minimal service logic to pass it, depending only on interfaces.
3. Add the HTTP handler and an httptest case in `internal/handler/*_test.go`.
4. `make test` — everything runs in-memory, no infra required.
5. Wire the real GORM/Redis implementations in `cmd/server/main.go` for production.
