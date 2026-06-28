# SpotSync - Parking Reservation System

A production-ready REST API for centralized parking reservation in airports and malls, built with Go following strict Clean Architecture principles.

## Tech Stack

- **Go** 1.22+
- **Echo Framework** - HTTP router & middleware
- **GORM** - ORM with PostgreSQL
- **PostgreSQL** - Database (NeonDB/Supabase compatible)
- **JWT** - Authentication via `golang-jwt/jwt/v5`
- **bcrypt** - Password hashing
- **go-playground/validator** - Request validation
- **godotenv** - Environment configuration

## Architecture

```
cmd/                          Entry point (wiring dependencies)
└── main.go

internal/
├── auth/                     Authentication module (register, login, JWT)
│   ├── dto/                  Auth request/response DTOs
│   ├── handler.go            HTTP layer
│   ├── service.go            Business logic (JWT gen, bcrypt)
│   └── register.go           Route registration
│
├── config/                   Database & environment config
│
├── domain/                   Business domain modules
│   ├── reservation/          Reservation feature
│   │   ├── dto/              Request/response DTOs
│   │   ├── entity.go         Domain model
│   │   ├── handler.go        HTTP layer
│   │   ├── service.go        Business logic (concurrent-safe booking)
│   │   ├── repository.go     GORM operations + row locking
│   │   └── register.go       Route registration
│   │
│   ├── user/                 User feature
│   │   └── ...               (same self-contained pattern)
│   │
│   └── zone/                 Parking zone feature
│       └── ...               (same self-contained pattern)
│
├── httpresponse/             Standard API response formatter
├── middlewares/              JWT verification & role-based guards
└── server/                   Echo server bootstrap
```

### Layer Responsibilities

| Layer              | Responsibility |
|--------------------|---------------|
| **Handler**        | Bind request, validate DTO, extract JWT claims, call service, return JSON |
| **Service**        | Business logic, authorization checks, capacity validation, calls repository |
| **Repository**     | GORM CRUD, transactions, row locking (`FOR UPDATE`) |
| **Auth**           | Registration, login, JWT generation/validation, bcrypt |

### Dependency Injection

Modules communicate through **interfaces defined by the consumer** (Go idiom). Adapters are wired in `cmd/main.go`:

```
auth.Service          ← domain/user.Repository  (UserRepository interface)
zone.Service          ← reservation.Repository  (ReservationQuerier interface)
reservation.Service   ← zone.Repository         (ZoneQuery interface)
```

No circular imports. Each domain module is independently testable.

## Setup

### Prerequisites

- Go 1.22+
- PostgreSQL

### 1. Clone & Install

```bash
git clone <repo-url> spotsync
cd spotsync
go mod download
```

### 2. Configure Environment

Copy `.env` and update values:

```env
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_NAME=spotsync
DB_USER=postgres
DB_PASS=postgres
JWT_SECRET=your-super-secret-key-change-in-production
```

### 3. Run

```bash
go run cmd/main.go
```

The server starts on `http://localhost:8080` and auto-migrates database tables.

## API Endpoints

### Authentication

| Method | Endpoint                | Auth     | Description          |
|--------|-------------------------|----------|----------------------|
| POST   | `/api/v1/auth/register` | Public   | Register new user    |
| POST   | `/api/v1/auth/login`    | Public   | Login, get JWT token |

### Parking Zones

| Method | Endpoint             | Auth   | Description                |
|--------|----------------------|--------|----------------------------|
| GET    | `/api/v1/zones`      | Public | List all zones + availability |
| GET    | `/api/v1/zones/:id`  | Public | Get single zone + availability |
| POST   | `/api/v1/zones`      | Admin  | Create a parking zone      |

### Reservations

| Method | Endpoint                               | Auth | Description                          |
|--------|----------------------------------------|------|--------------------------------------|
| POST   | `/api/v1/reservations`                 | User | Create reservation (concurrency-safe)|
| GET    | `/api/v1/reservations/my-reservations` | User | Get current user's reservations      |
| DELETE | `/api/v1/reservations/:id`             | User | Cancel own reservation               |
| GET    | `/api/v1/reservations`                 | Admin| List all reservations                |

## Concurrency Safety

Reservation creation uses **GORM Transaction + Row Locking** (`FOR UPDATE`) to prevent overbooking:

```go
tx.Transaction(func(tx *gorm.DB) error {
    tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&zone, zoneID)
    var count int64
    tx.Model(&Reservation{}).Where("zone_id = ? AND status = ?", zoneID, "active").Count(&count)
    if int(count) >= zone.TotalCapacity {
        return ErrZoneFull  // → 409 Conflict
    }
    return tx.Create(&reservation).Error
})
```

Returns **409 Conflict** when a zone is fully booked.

## Standard Response Format

```json
{
  "success": true,
  "message": "Operation successful",
  "data": { ... }
}
```

```json
{
  "success": false,
  "message": "Error description",
  "errors": "details"
}
```

## HTTP Status Codes

| Code | Description              |
|------|--------------------------|
| 200  | OK                       |
| 201  | Created                  |
| 400  | Bad Request              |
| 401  | Unauthorized             |
| 403  | Forbidden                |
| 404  | Not Found                |
| 409  | Conflict (zone full)     |
| 500  | Internal Server Error    |

## Deployment

### Build

```bash
go build -o spotsync cmd/main.go
```

### Run Binary

```bash
./spotsync
```

### Environment Variables (Production)

Set these on your deployment platform (Railway, Render, Fly.io, etc.):

- `PORT` - Server port
- `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASS` - Database connection
- `JWT_SECRET` - Strong random secret for token signing
