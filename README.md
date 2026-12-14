# TripFactory — B2B Hotel Marketplace

Full-stack **Wholesale B2B Hotel Marketplace** built with **Go (`go.laravel.com` v0.3.0)**, **PostgreSQL**, and **React 19 + TypeScript + Tailwind CSS v4**.

## Architecture Overview
- **`sample-1/`** — Shared Go backend following a clean **Controller (`handlers/`) → Service (`services/`) → Repository (`repositories/`)** architecture (zero `db`/`model` calls in handlers) + PostgreSQL migrations & modular seeders + **SuperAdmin / Admin / Hotelier Portal** (React 19 + Inertia.js v3, port `8000`) + stateless **B2B Travel Agent REST APIs (`/api/v1/*`)**.
- **`b2b-agent-portal/`** — Standalone **B2B Travel Agent Portal SPA** (React 19 + Vite + React Router v7, port `5174` / `5175`) communicating exclusively via `/api/v1/*` with zero direct database access.

### Code Reviewer's Map (`sample-1/`)
| Layer / Folder | Responsibility |
| --- | --- |
| `routes/` | `web.go` (portal routes) & `api.go` (`/api/v1/*` Travel Agent APIs) |
| `handlers/` | Thin HTTP Controllers only (validation, auth, `services.From(r).*`, HTTP/Inertia response) |
| `services/` | Domain business rules, transactions, decimal pricing, DI container (`services.go`), mock unit tests |
| `repositories/` | Segregated Go interfaces (`interfaces.go`) & PostgreSQL SQL implementations (`*_postgres.go`) |
| `models/` | Domain structs & compile-time role/permission constants (`role.go`, `permissions.go`, etc.) |
| `rbac/` | Runtime HTTP middleware (`Role`, `Permission`), abilities & per-admin territory scoping (`scope.go`) |
| `policies/` | Resource-level ownership policies (`hotel.go`) |
| `audit/` & `confirmations/` | Audit trail recorder & TripFactory-mediated confirmation / HCN relay |
| `database/migrations/` | All 22 ordered PostgreSQL DDL migrations (including `roles`, `permissions`, `role_permissions`, `user_permissions`, `admin_hotels`) |
| `database/seeders/` | Thin orchestrator (`seeders.go`), core seeders (`rbac_seeder.go`, `taxonomies.go`, `users_seeder.go`), and optional demo data (`demo/`) |
| `resources/js/` | React 19 + TypeScript Inertia frontend (`pages/`, `components/`, `layouts/`) |
| `tests/feature/` | 24 end-to-end PostgreSQL integration tests |

---

## Prerequisites
Install the following on your machine before running locally:
- **Go** `1.23+` (`go version`)
- **Node.js** `22+` & **npm** (`node -v`, `npm -v`)
- **PostgreSQL** `15+` (tested with PostgreSQL 19 on `127.0.0.1:5432`)

---

## Step-by-Step Local Setup

### 1. Clone the Repository
```bash
git clone https://github.com/anshikaaaa16/review.git
cd review
```

### 2. Create the PostgreSQL Database
Make sure PostgreSQL is running, then create a database (for example, `hello`):
```sql
CREATE DATABASE hello;
```
On Windows PowerShell, you can check/start the PostgreSQL service with:
```powershell
Get-Service postgresql*
# Start-Service postgresql-x64-19
```

### 3. Configure `sample-1/.env`
Copy the example environment file and configure your PostgreSQL connection string:
```bash
cd sample-1
cp .env.example .env
```
Edit `sample-1/.env` and set:
```env
APP_NAME=TripFactory
APP_URL=http://127.0.0.1:8000
DATABASE_URL=postgres://postgres:YOUR_PASSWORD@127.0.0.1:5432/hello?sslmode=disable
CORS_ALLOWED_ORIGINS=http://localhost:5174,http://127.0.0.1:5174,http://localhost:5175,http://127.0.0.1:5175
```
Generate an application key:
```bash
go run . key:generate
```

### 4. Run Database Migrations & Seeders
Inside `sample-1/`:
```bash
go mod download
go run . migrate
go run . db:seed
```
This creates all tables (22 migrations) and seeds roles, permissions, taxonomies, demo hotels, room types, and accounts.

### 5. Install Frontend Dependencies & Start Backend (`:8000`)

#### Option A — Hot-Reload Dev Mode (Recommended for Development)
In **Terminal 1** (`sample-1/`):
```bash
cd sample-1
npm install
npm run dev
```
This starts the Go server (`http://127.0.0.1:8000`), queue worker, and Vite dev server together.

#### Option B — Compiled Production-Like Binary
In **Terminal 1** (`sample-1/`):
```bash
cd sample-1
npm install
npm run build
go build -o app.exe .   # Linux/macOS: go build -o app .
```
Remove `sample-1/public/hot` if it exists from an earlier dev run, then serve:
```bash
./app.exe serve         # Linux/macOS: ./app serve
```

Run `Get-Process -Name app,main,air -ErrorAction SilentlyContinue | Stop-Process -Force` before starting the server so no old process keeps holding port `8000`


### 6. Start the Standalone B2B Travel Agent Portal (`:5174`)
In **Terminal 2** (`b2b-agent-portal/`):
```bash
cd b2b-agent-portal
npm install
npm run dev
```
Vite proxies `/api/v1/*` and `/storage/*` automatically to `http://127.0.0.1:8000`.
- Open **http://127.0.0.1:5174** (or whichever port Vite prints in the terminal, e.g., `5175`).

---

## Seeded Demo Login Accounts

| Role | Portal URL | Email | Password |
| --- | --- | --- | --- |
| **SuperAdmin** | `http://127.0.0.1:8000/login` | `superadmin@example.com` | `password` |
| **Admin** | `http://127.0.0.1:8000/login` | `admin@example.com` | `password` |
| **Hotelier** | `http://127.0.0.1:8000/login` | `hotelier@example.com` | `password` |
| **Travel Agent** | `http://127.0.0.1:5174/login` | `agent@example.com` | `password` |

---

## Running Automated Tests & Type-Checks

### Go Unit & Feature Tests (25 Tests Total)
```bash
cd sample-1
go test -v ./services ./tests/feature
```

### Frontend Type-Check & Build
```bash
# Admin / SuperAdmin / Hotelier Portal
cd sample-1
npm run types:check && npm run build

# Standalone B2B Travel Agent Portal
cd b2b-agent-portal
npm run types:check && npm run build
```

---

## Troubleshooting
- **Blank page on `http://127.0.0.1:8000` when running `app.exe serve`:** Delete `sample-1/public/hot` — that file tells the backend to load assets from Vite's dev server (`localhost:5173`) instead of `public/build/`.
- **Port `8000` already in use on Windows:**
  ```powershell
  Get-Process -Name app -ErrorAction SilentlyContinue | Stop-Process -Force
  ```
- **Agent Portal API/CORS error:** Verify the Go backend is running on `http://127.0.0.1:8000` (`curl http://127.0.0.1:8000/api/version`) and that your Agent Portal port is included in `CORS_ALLOWED_ORIGINS` in `sample-1/.env`.
