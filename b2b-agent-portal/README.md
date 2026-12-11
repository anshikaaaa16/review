# TripFactory B2B Travel Agent Portal

Standalone React 19 + TypeScript + Vite + Tailwind CSS v4 frontend for **Travel Agents** communicating exclusively via REST APIs (`/api/v1/*`) with the shared TripFactory Go backend (`../sample-1`).

## Architecture
- **Shared Backend (`../sample-1`, port `8000`)**: Manages PostgreSQL database, Admin & Hotelier web portals, pre-purchased room allotment (`platform_allotment`), B2B resale markup pricing, and `/api/v1/*` Travel Agent REST APIs.
- **Separate B2B Travel Agent Portal (`./`, port `5174`)**: Standalone SPA authenticating with SHA-256 Bearer tokens (`Authorization: Bearer <token>`).

## Running Locally
1. Start the Go backend in `../sample-1`:
   ```bash
   cd ../sample-1
   go run . migrate
   go run . db:seed
   go run . serve
   ```
2. Start the B2B Travel Agent Portal:
   ```bash
   cd ../b2b-agent-portal
   npm install
   npm run dev
   ```
3. Open **http://localhost:5174** and sign in with a seeded agency account:
   - `agent@example.com` / `password` (**Skyline Holidays B2B**)
   - `meera@wanderlustb2b.com` / `password` (**Wanderlust Corporate Travels**)
