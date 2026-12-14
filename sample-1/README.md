# TripFactory Backend & Operations Portal (`sample-1`)

Go (`go.laravel.com`) + PostgreSQL + React 19 (Inertia.js) backend powering the **SuperAdmin, Admin & Hotelier Portals** and the stateless **`/api/v1/*` B2B Travel Agent API**.

See the root [`../README.md`](../README.md) for full local setup, demo credentials, and troubleshooting.

---

## Clean Layered Architecture (Controller → Service → Repository)

```text
sample-1/
├── main.go                    # Application entry point
├── bootstrap/app.go           # Framework wiring (routes, middleware, DB, DI services)
├── routes/
│   ├── web.go                 # Web/Inertia routes (Admin, SuperAdmin, Hotelier)
│   └── api.go                 # Stateless /api/v1/* Travel Agent REST API routes
├── middleware/cors.go         # Global CORS middleware for standalone Agent Portal
├── handlers/                  # Thin HTTP Controllers ONLY (0 direct db/model imports)
│   ├── admin*, superadmin/    # Admin & SuperAdmin HTTP controllers
│   ├── hotelier*/             # Hotelier HTTP controllers
│   ├── hotels/, hotelmedia/   # Property & media HTTP controllers
│   ├── roomtypes/, roominventories/
│   ├── api/agent/, apitokens/ # Agent REST API & Bearer token guard
│   └── auth/, welcome/        # Session login/logout & landing
├── services/                  # Business Logic Layer (transport-agnostic, unit-testable)
│   ├── services.go            # Central DI container resolved via services.From(r)
│   ├── booking_service_test.go# Zero-DB unit test using in-memory mock repositories
│   └── *_service.go           # Pricing, Bookings, Allotments, Catalog, Branding, Auth, Ops, etc.
├── repositories/              # Data Access Layer (Go interfaces + PostgreSQL SQL)
│   ├── interfaces.go          # Segregated repository interfaces (DIP / ISP)
│   └── *_postgres.go          # Concrete PostgreSQL implementations
├── models/                    # Domain structs & compile-time role/permission constants
├── policies/hotel.go          # Resource ownership & authorization policies
├── rbac/                      # Runtime RBAC middleware, abilities & admin territory scoping
├── audit/audit.go             # Audit trail recorder
├── confirmations/dispatcher.go# TripFactory-mediated booking confirmation & HCN relay
├── database/
│   ├── migrations/            # Ordered PostgreSQL DDL migrations (incl. roles & permissions tables)
│   ├── seeders/               # Core seeders (rbac, taxonomies, users) + isolated demo/
│   └── factories/             # Test factories
├── resources/                 # React 19 + TypeScript + Tailwind CSS v4 Inertia frontend
└── tests/feature/             # 24 end-to-end PostgreSQL feature tests
```

## Quick Commands

```bash
go run . migrate                         # Run all PostgreSQL migrations
go run . db:seed                         # Run core + demo seeders
go test -v ./services ./tests/feature    # Run unit tests + all 24 feature tests
npm run types:check && npm run build     # Type-check & compile Inertia frontend
```

