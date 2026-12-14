# Engineering & AI Collaboration Guide (`SKILL.md`)

Architectural standards, DB-driven RBAC + caching design, and code-review expectations for **TripFactory B2B Hotel Marketplace** (`api/` + `frontend/`).

---

## 1. Strict 1:1 Controller -> Service -> Repository Pattern

Every backend resource in `api/` follows a strict 3-layer boundary with **one focused service and repository per domain resource/model**:

```text
HTTP Request
   |
   v
Route Middleware (auth + rbac.Portal + rbac.Permission)   [api/routes/]
   |
   v
Thin HTTP Controller                                       [api/handlers/<resource>/]
   |  - Parse route/query/JSON params & run r.Validate[...]
   |  - Delegate to services.From(r).<ResourceService>.*
   |  - Map domain errors (ValidationError / ErrNotFound / ErrForbidden) -> HTTP 422 / 404 / 403
   |  - ZERO direct imports of go.laravel.com/db or go.laravel.com/model
   v
Domain Service (Transport-Agnostic Business Rules)         [api/services/<resource>_service.go]
   |  - Depends ONLY on Go interfaces from api/repositories/ (Dependency Inversion)
   |  - Owns validation rules, pricing math, transactions, RBAC cache invalidation
   |  - Unit-testable in 0.00s with in-memory fakes (no PostgreSQL needed)
   v
Repository (Data Access & SQL Isolation)                   [api/repositories/<resource>_repository.go]
      - Encapsulates all SQL, row locks (FOR UPDATE), and batch queries
      - Never performs HTTP or business validation logic
```

### 1:1 Resource Map (`services.From(r)`)
| Resource / Model | Handler (`api/handlers/`) | Service (`api/services/`) | Repository (`api/repositories/`) |
| --- | --- | --- | --- |
| **User** | `users/` (`/admin/users`) | `UserService` | `UserRepository` (`user_repository.go`) |
| **Role & Permission** | `roles/` (`/admin/roles`) | `RoleService` | `RoleRepository` (`role_repository.go`) |
| **Account (Self)** | `hotelierprofile/` (`/account`) | `AccountService` | `UserRepository` |
| **Hotelier** | `hoteliers/` (`/admin/hoteliers`) | `HotelierService` | `UserRepository` |
| **Agent** | `adminagents/` (`/admin/agents`) | `AgentService` | `AdminAgentRepository` |
| **Taxonomy** | `masterdata/` (`/admin/master-data`) | `TaxonomyService` | `MasterDataRepository` |
| **Hotel & Media** | `hotels/`, `hotelmedia/` | `HotelService` | `HotelRepository` |
| **Hotel Curation** | `adminhotels/` | `HotelCurationService` | `HotelCurationRepository` |
| **Room Type** | `roomtypes/` | `RoomTypeService` | `RoomRepository` |
| **Room Inventory** | `roominventories/` | `RoomInventoryService` | `RoomRepository` |
| **Booking** | `api/agent/bookings*`, `adminbookings/`, `hotelierbookings/` | `BookingService` / `OpsService` | `BookingRepository` |
| **Allotment Purchase** | `adminpurchases/`, `hotelierbookings/` | `AllotmentService` / `OpsService` | `AllotmentPurchaseRepository` |
| **Branding** | `adminbranding/` | `BrandingService` | `BrandingRepository` |
| **Catalog** | `api/agent/catalog*`, `calendar.go` | `CatalogService` | `CatalogRepository` |
| **Auth & Tokens** | `auth/`, `api/agent/auth.go`, `apitokens/` | `AuthService` | `AuthRepository` |

---

## 2. Middleware-First, DB-Driven RBAC Flow

### Core Principle: Zero Hardcoded Roles or Permission Files
- **No `models/permissions.go` and no hardcoded role constants.**
- `roles` table carries DB-driven metadata (`2026_12_10_200000_add_rbac_flags_to_roles.go`):
  - `is_superadmin BOOLEAN` - grants wildcard permission bypass without hardcoding `role == "superadmin"`.
  - `portal_access VARCHAR(32)` - `'admin'`, `'hotelier'`, or `'agent'`, controlling login redirects and portal middleware without hardcoding role names.
- New custom roles (e.g., `finance`, `support`, `auditor`) can be created at runtime via `/admin/roles` or SQL and immediately work across login, middleware, user assignment, and filters.

### Request Enforcement Order
1. **Authentication middleware:** `auth.Authenticate{}` (Web session) or `auth.Via(apitokens.User)` (Bearer token for `/api/v1/*`).
2. **Portal middleware:** `rbac.Portal("admin")`, `rbac.Portal("hotelier")`, or `rbac.Portal("agent")` - checks `roles.portal_access` via cache.
3. **Permission middleware:** `rbac.Permission("booking.view")`, `rbac.Permission("admin.update")`, `rbac.Permission("role.manage")`, etc. - applied in `routes/web.go` and `routes/api.go`, **never duplicated as manual role checks inside handlers**.
4. **Resource ownership / territory scope:** Enforced in `policies/` (e.g., `policies.UpdateHotel`) and `rbac.AdminHotelScope` / `rbac.CanAdminAccessHotel` inside Services.

### Safety Invariants for User & SuperAdmin Management
- **Role Upgrade / Downgrade:** Allowed for any DB role, **except** downgrading yourself or downgrading the **last remaining SuperAdmin**.
- **SuperAdmin Deletion:** Self-deletion and deleting the **last remaining SuperAdmin** return `422 Unprocessable Entity`. Deleting another SuperAdmin succeeds (`204 No Content`) when >=2 SuperAdmins exist, enabling safe offboarding with full audit logging.

---

## 3. Cache-First RBAC Caching Strategy (`api/rbac/cache.go`)

- **Read Path (Cache-First):**
  - `rbac.Resolve(ctx, user)` checks an in-memory `sync.RWMutex` TTL cache (default `15s`, configurable via `RBAC_CACHE_TTL`) keyed by `(userID, roleID)`.
  - **Cache Hit:** O(1) lookup, **0 PostgreSQL queries** for `HasPermission`, `HasAnyPermission`, `PortalAccess`, `IsSuperAdmin`, `UserRole`, and `UserPermissionItems`.
  - **Cache Miss:** Loads `roles.*` + effective `permissions.*` (combining `role_permissions` defaults with `user_permissions` overrides) in one DB round-trip and caches the immutable `AuthSnapshot`.
- **Write-Through Invalidation:**
  - `rbac.InvalidateUser(userID)` is called immediately on `UserService.Create`, `UserService.Update`, `UserService.Delete`, `HotelierService.Delete`, and `AgentService.Delete`.
  - `rbac.InvalidateRole(roleID)` / `rbac.InvalidateAll()` is called immediately on `RoleService.Create`, `RoleService.Update`, and `RoleService.Delete`.
  - Changing `user.RoleID` also automatically misses any entry cached for the old `roleID`.
- **Horizontal Scaling Path:** Swap `CacheStore` internals with Redis + pub/sub invalidation when running multiple replicas; the `rbac.*` public API remains unchanged.

---

## 4. Prompting & Code-Review Expectations for AI

When using AI coding assistants on this repository, enforce these rules in every prompt and PR review:

1. **Specify Boundaries Up Front:** Always specify which layer owns the change (`routes/` -> `handlers/` -> `services/` -> `repositories/`). Reject any PR where a handler imports `go.laravel.com/db` or `go.laravel.com/model`.
2. **Ban Hardcoded Lists:** Never accept hardcoded role arrays, permission whitelists, or switch-on-role-name branches in frontend or backend. Always derive options and capabilities from PostgreSQL (`roles`, `permissions`, `role_permissions`, `user_permissions`).
3. **Eliminate N+1 Queries:** In list endpoints (e.g., `UserService.List`), batch-load related tables in O(1) queries and join in memory rather than querying per row inside a `for` loop.
4. **Keep Services 1:1 with Resources:** Do not dump unrelated operations into catch-all services. Split cleanly by domain resource/model.
5. **Invalidate Caches on Every Mutation:** Any write affecting `users.role_id`, `user_permissions`, `roles`, or `role_permissions` MUST call `rbac.InvalidateUser` / `rbac.InvalidateRole` / `rbac.InvalidateAll`.
6. **Verify Line-by-Line & Run All Tests:** Before merging, always run:
   - `cd api && go test -v ./rbac ./services ./tests/feature`
   - `cd api && npm run types:check && npm run build`
   - `cd frontend && npm run types:check && npm run build`