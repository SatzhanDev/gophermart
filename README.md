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

- structured logging with zap

- unit and handler tests

---

# Architecture

The project follows layered architecture:

```text

handler → service → repository → PostgreSQL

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

---

# Swagger UI

Run Swagger UI locally:

```bash

docker run -p 8082:8080 \

  -e SWAGGER_JSON=/openapi.yaml \

  -v $(pwd)/docs/openapi.yaml:/openapi.yaml \

  swaggerapi/swagger-ui
  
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

specification.md

```