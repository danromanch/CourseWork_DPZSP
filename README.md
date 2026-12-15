# SportBook

Online booking of sports halls and sections (course project, variant 1).
Go + PostgreSQL backend, Vue 3 + TypeScript frontend, everything starts with Docker.

## Run

```bash
docker compose up --build
```

Open http://localhost:8080.

| Role   | Email                   | Password  |
|--------|-------------------------|-----------|
| Client | client@sportbook.local  | client123 |
| Admin  | admin@sportbook.local   | admin123  |

Demo halls, sections, trainers, a 14-day schedule and one promotion are created on the first start (`SEED=true`).

## Features

- Catalog of halls, sections and trainers, filters by sport, level and age group
- Booking of a seat in a section or of a whole hall, price quote before paying, cancellation
- Personal cabinet: booking history, profile with photo, memberships (one-time, monthly, corporate), loyalty card
- Loyalty: standard, premium and corporate cards, bonus points for every booking
- Notifications: booking confirmed, reminder 24 h before, bonus awarded, new section, new promotion
- Admin panel: halls, sections, trainers, schedule, promotions, bookings, reports

## Architecture

```
Vue SPA ──HTTP/JSON──> httpapi (controllers) ──> booking.Facade / services ──> store (PostgreSQL)
                                                     │
                                                     ├── pricing   Strategy + Decorator
                                                     ├── booking   State + Facade
                                                     ├── loyalty   Factory Method
                                                     ├── events    Observer
                                                     ├── notify    Adapter (channels)
                                                     └── payment   Adapter (gateway)
```

| GoF pattern | Where | Why |
|---|---|---|
| Strategy | `internal/pricing` | price depends on the membership type |
| Decorator | `internal/pricing` | promotion and premium-pool rules stack on a price |
| State | `internal/booking/state.go` | booking lifecycle and allowed transitions |
| Observer | `internal/events` | booking does not know about bonuses and notifications |
| Factory Method | `internal/loyalty/card.go` | creates cards with their own bonus rules |
| Facade | `internal/booking/facade.go` | one entry point for quote, payment, confirmation |
| Adapter | `internal/payment`, `internal/notify` | provider and channels hide behind our interfaces |

Principles: SOLID (small consumer-side interfaces, wiring only in `cmd/server/main.go`), GRASP (Controller, Information Expert, Creator, Pure Fabrication, Indirection, Protected Variations), KISS, YAGNI (no ORM, no broker, no extra roles), DRY (one error mapper, generic row scanning, one CRUD component in the admin UI).

UML sources (PlantUML) are in `docs/diagrams`.

## REST API

Public: `POST /api/auth/register`, `POST /api/auth/login`, `GET /api/halls|trainers|sports|sections|sessions|promotions`

Authorized: `GET|PUT /api/me`, `POST /api/me/photo`, `GET /api/sessions/{id}/quote`, `GET|POST /api/bookings`, `POST /api/bookings/{id}/cancel`, `GET|POST /api/memberships`, `GET /api/loyalty`, `POST /api/loyalty/upgrade`, `GET /api/notifications`, `POST /api/notifications/read`

Admin (`/api/admin`): `stats`, `bookings`, CRUD for `halls`, `trainers`, `sections`, `sessions` (create/delete), `promotions`.

## Development

```bash
# database
docker run -d --name sb-pg -e POSTGRES_USER=sportbook -e POSTGRES_PASSWORD=sportbook -e POSTGRES_DB=sportbook -p 5432:5432 postgres:16-alpine
# backend
cd backend && go run ./cmd/server        # :8080
go test ./...
# frontend
cd frontend && npm install && npm run dev  # :5173, proxies /api
```
