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

Demo halls, sections, trainers, tiers for every hall and section, a 30-day schedule (section classes plus hourly hall slots) and one promotion are created on the first start (`SEED=true`).

## Features

- Landing page and a separate catalog with three lists: sections (classes with a trainer), halls (hourly rental) and trainers; filters by sport, level and age group
- «Бронювати» opens a calendar of available dates, then free hours, then the tiers of that hall or section (each one has its own set of up to 4)
- Checkout with a mock card payment: only the card `4111 1111 1111 1111` is approved (any future expiry, any 3-digit CVC); other cards are declined with a reason
- Booking is either for one day, or a membership for a period: pick the first day, the plan (different for every hall and section: own price, duration, discount) and the membership discounts bookings at that place from that day until the end of the period
- Personal cabinet: booking history, profile with photo, loyalty card (upgrade is paid with the same mock card form)
- Loyalty: standard, premium and corporate cards, bonus points for every booking (1 point = 1 UAH, can be spent on the checkout page; points are refunded if the booking is cancelled); some halls and sections are marked «без бонусів» and do not take part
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
| Strategy | `internal/pricing` | price of a tier: per class for a section, per hour for a hall rental |
| Decorator | `internal/pricing` | membership, promotion and premium-pool rules stack on a price |
| State | `internal/booking/state.go` | booking lifecycle and allowed transitions |
| Observer | `internal/events` | booking does not know about bonuses and notifications |
| Factory Method | `internal/loyalty/card.go` | creates cards with their own bonus rules |
| Facade | `internal/booking/facade.go` | one entry point for quote, payment, confirmation |
| Adapter | `internal/payment`, `internal/notify` | the legacy card provider (cents, `MakeTransaction`) and the channels hide behind our interfaces |

Principles: SOLID (small consumer-side interfaces, wiring only in `cmd/server/main.go`), GRASP (Controller, Information Expert, Creator, Pure Fabrication, Indirection, Protected Variations), KISS, YAGNI (no ORM, no broker, no extra roles), DRY (one error mapper, generic row scanning, one CRUD component in the admin UI).

UML diagrams are in `docs/diagrams` (PNG). Sources: Mermaid files in `docs/diagrams/mmd`, plus `gen_usecase.py` and `gen_architecture.py` for the two hand-laid-out SVG diagrams; `render.mjs` renders them (`npm i mermaid playwright`, then `node render.mjs path/to/mermaid.min.js out-dir`).

## REST API

Public: `POST /api/auth/register`, `POST /api/auth/login`, `GET /api/halls|halls/{id}|trainers|sports|sections|sections/{id}|tiers|membership-plans|sessions|promotions` (`sessions` takes `sectionId` or `hallId`, `kind`, `from`, `to`; `tiers` takes `hallId` or `sectionId`)

Authorized: `GET|PUT /api/me`, `POST /api/me/photo`, `GET /api/sessions/{id}/quote?tierId=`, `GET /api/bookings`, `POST /api/bookings` (`{sessionId, tierId, usePoints, card}`), `POST /api/bookings/{id}/cancel`, `GET /api/loyalty`, `GET|POST /api/memberships` (`{planId, from, card}`), `POST /api/loyalty/upgrade` (`{tier, card}`), `GET /api/notifications`, `POST /api/notifications/read`

Admin (`/api/admin`): `stats`, `bookings`, CRUD for `halls`, `trainers`, `sections`, `tiers`, `membership-plans`, `promotions`, and `sessions` (create/delete).

A declined payment returns HTTP 402 with the reason from the gateway.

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
