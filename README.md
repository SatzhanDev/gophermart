# Gophermart

Gophermart is a loyalty system backend service written in Go.

The service allows users to register, upload order numbers, receive loyalty accruals from an external accrual system, manage their balance, and withdraw loyalty points.

---

# Features

- JWT authentication and authorization
- PostgreSQL storage
- database migrations
- order upload and processing
- Luhn algorithm validation
- external accrual system integration
- background accrual processor
- balance calculation
- withdrawals support
- graceful shutdown
- gzip request/response support
- CORS support
- structured logging with zap
- unit and handler tests
- Docker Compose orchestration
- Swagger/OpenAPI documentation

---

# Architecture

The project follows layered architecture:

```text
handler → service → repository → PostgreSQL
```

Infrastructure overview:

```text
Swagger UI ---> Gophermart API ---> PostgreSQL
                        |
                        v
                  Accrual Service
```

Project structure:

```text
cmd/
internal/
├── accrual/
├── auth/
├── config/
├── handler/
├── logger/
├── middleware/
├── models/
├── repository/postgres/
├── service/
docs/
migrations/
```

---

# Tech Stack

- Go
- PostgreSQL
- chi router
- JWT
- zap logger
- golang-migrate
- Docker
- Docker Compose
- Swagger/OpenAPI
- testify

---

# Environment Variables

| Variable | Description | Example |
|---|---|---|
| `RUN_ADDRESS` | HTTP server address | `localhost:8080` |
| `DATABASE_URI` | PostgreSQL DSN | `postgres://postgres:postgres@localhost:5433/gophermart?sslmode=disable` |
| `ACCRUAL_SYSTEM_ADDRESS` | External accrual service address | `http://localhost:8081` |
| `JWT_SECRET` | JWT signing secret | `dev-secret` |

---

# Run Locally

## 1. Start PostgreSQL

Example DSN:

```text
postgres://postgres:postgres@localhost:5433/gophermart?sslmode=disable
```

## 2. Export environment variables

```bash
export RUN_ADDRESS='localhost:8080'

export DATABASE_URI='postgres://postgres:postgres@localhost:5433/gophermart?sslmode=disable'

export ACCRUAL_SYSTEM_ADDRESS='http://localhost:8081'

export CORS_ALLOWED_ORIGINS='http://localhost:8082'

export JWT_SECRET='dev-secret'
```

## 3. Run accrual system

```bash
chmod +x cmd/accrual/accrual_darwin_arm64

./cmd/accrual/accrual_darwin_arm64 -a localhost:8081
```

## 4. Run application

```bash
go run ./cmd/gophermart
```

---

# Run with Docker Compose

Start full stack:

```bash
docker compose up --build
```

Services:

| Service | URL |
|---|---|
| Gophermart API | http://localhost:8080 |
| Swagger UI | http://localhost:8082 |
| Accrual System | http://localhost:8081 |
| PostgreSQL | localhost:5433 |

Stop services:

```bash
docker compose down
```

---

# API Documentation

All protected endpoints require:

```http
Authorization: Bearer <token>
```

## Register User

```http
POST /api/user/register
Content-Type: application/json
```

Request:

```json
{
  "login": "user1",
  "password": "123"
}
```

Responses:

| Code | Description |
|---|---|
| `200` | user registered |
| `400` | invalid request |
| `409` | login already exists |
| `500` | internal server error |

## Login User

```http
POST /api/user/login
Content-Type: application/json
```

Request:

```json
{
  "login": "user1",
  "password": "123"
}
```

Responses:

| Code | Description |
|---|---|
| `200` | authenticated |
| `400` | invalid request |
| `401` | invalid credentials |
| `500` | internal server error |

## Upload Order

```http
POST /api/user/orders
Authorization: Bearer <token>
Content-Type: text/plain
```

Request:

```text
79927398713
```

## Get Orders

```http
GET /api/user/orders
Authorization: Bearer <token>
```

## Get Balance

```http
GET /api/user/balance
Authorization: Bearer <token>
```

## Withdraw Points

```http
POST /api/user/balance/withdraw
Authorization: Bearer <token>
Content-Type: application/json
```

## Get Withdrawals

```http
GET /api/user/withdrawals
Authorization: Bearer <token>
```

---

# Swagger UI

Swagger UI is available at:

```text
http://localhost:8082
```

OpenAPI specification:

```text
docs/openapi.yaml
```

---

# Logging

The service uses structured logging with zap.

Logged events include:

- HTTP requests
- panic recovery
- accrual processing errors
- withdrawal operations
- server lifecycle events

---

# Graceful Shutdown

The application supports graceful shutdown:

- stops accepting new connections
- waits for active requests
- stops background accrual processor
- closes resources correctly

---

# Gzip Support

The service supports:

- gzip-compressed requests
- gzip-compressed responses

---

# Tests

Run all tests:

```bash
go test ./...
```

Run tests with coverage:

```bash
go test ./... -cover
```

---

# Static Analysis

```bash
go vet ./...
```

---

# Build

```bash
go build ./...
```

---

# Specification

Original project specification:

```text