# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

`tis-euprava` is a student project modelling a Serbian e-government ("eUprava") portal. It is a **polyglot microservices system**: three independent **Go 1.25** backend services (stdlib `net/http`, no web framework) + a **React 19 / TypeScript / Vite** single-page frontend, all sharing **one PostgreSQL 15 database**, orchestrated by Docker Compose. Code comments and all UI text are in Serbian.

Services (each is its own Go module under `backend/`, with its own `Dockerfile` and `.env`):

| Service | Dir | Port | Responsibility |
|---|---|---|---|
| SSO Auth | `backend/sso-auth` | 8001 | Identity, registration, JWT issuance + validation, sessions |
| MUP Građani | `backend/mup-gradjani` | 8002 | Citizen services: requests, appointments, payments, certificates |
| ZZS Statistika | `backend/zzs-statistika` | 8003 | Statistics bureau: surveys, MUP-data import, analytics, reports |
| Frontend | `frontend` | 5173 | React SPA fronting all three services |
| Postgres | (image) | 5432 | Shared DB `euprava`; schema seeded from root `init.sql` |

Roles across the system: `CITIZEN`, `MUP_OFFICER`, `ZZS_ANALYST`.

## Commands

Run the whole stack (from repo root):
```
docker compose up --build
```
Frontend at :5173, sso :8001, mup :8002, zzs :8003, postgres :5432. Postgres runs `init.sql` **only on first volume init** — after changing `init.sql` you must recreate the volume: `docker compose down -v && docker compose up --build`.

Frontend (local dev, from `frontend/`):
```
npm install
npm run dev          # Vite dev server on :5173
npm run build        # tsc -b (typecheck) + vite build
npm run lint         # ESLint (flat config, eslint.config.js)
npm run test:run     # Vitest once   |  npm test = watch  |  npm run test:e2e = Playwright
```
There is no separate typecheck script — type errors surface via `npm run build` (`tsc -b`).

Backend (per service, from `backend/<service>/`):
```
go build ./cmd       # build; entry point is cmd/main.go
go vet ./...
go test ./...        # (no *_test.go files exist yet)
```

Integration smoke test (after the stack is up), from repo root:
```
pwsh ./run_e2e.ps1
```
Drives register/login (:8001) → citizen profile/request/payment/appointment/certificate (:8002) → checks zzs-service received the events. This is the de-facto end-to-end check.

Seeded demo accounts (from `init.sql`) all use password **`Test123!`** — covering `CITIZEN`, `MUP_OFFICER`, and `ZZS_ANALYST` roles.

## Backend architecture

Every service follows the same clean/hexagonal layering under `internal/`:
```
internal/
  api/          HTTP layer: router.go, auth_middleware.go, handlers/
  config/       config.go — env loading + OpenDB (builds postgres:// DSN)
  domain/       plain structs + enums (JSON tags only; no DB tags)
  repository/   interfaces + postgres_*.go implementations (raw SQL)
  service/      business logic, depends on repository interfaces
  integration/  outbound HTTP clients to other services (mup only)
```
Dependencies are wired **manually in each `cmd/main.go`** (repos → services → router); see `backend/mup-gradjani/cmd/main.go` for the canonical example.

- **No ORM.** Persistence is raw parameterized SQL (`$1,$2…`) over `database/sql` with the pgx stdlib driver, hand-written `rows.Scan`. Each repo interface has a `PostgresXxxRepository` impl and asserts conformance via `var _ XxxRepository = (*PostgresXxxRepository)(nil)`.
- **Routing is manual `http.ServeMux`** — no router library, so no path params. Collection paths (`/api/requests`) and item paths (`/api/requests/`) are registered separately and a hand-written sub-router (e.g. `request_router.go`) inspects the URL suffix via `strings.TrimPrefix`. Handlers are **closures** that capture their services (`func Requests(svc,…) http.HandlerFunc`) and switch on `r.Method`. JSON helpers live in each service's `handlers/response.go`.
- **Shared DB, shared schema.** All services connect to the same `euprava` database. The full schema for all three lives in the root `init.sql` (mounted into the container), including cross-schema FKs (e.g. `citizens.user_id → users.id`). Domain structs mirror these tables but mapping is manual in the repo layer.

### Auth flow (important)
Authentication is **centralized in SSO; other services validate remotely.**
- SSO (`backend/sso-auth/internal/service/`): `Login` checks a bcrypt hash, creates a DB `sessions` row (opaque refresh token stored only as SHA-256 hash), and signs a short-lived **HS256 JWT** whose claims include `sub` (userID), `role`, and `sid` (session id). `Refresh` rotates sessions; `ValidateBearer` verifies the signature **and** that the `sid` session is still active (stateful revocation on top of stateless JWT).
- MUP & ZZS each have an `internal/api/auth_middleware.go` that, on every request, calls `GET {SSO_BASE_URL}/auth/token/validate` with the incoming `Authorization` header, then injects `X-Auth-User-Id` / `X-Auth-Role` headers for handlers. Handlers do authorization by reading the role header (e.g. `CITIZEN` is scoped to their own record; staff see all).
- **Known weakness:** ZZS's middleware (`backend/zzs-statistika/internal/api/auth_middleware.go`) has a fallback that base64-decodes the JWT payload **without verifying the signature** (`parseJWTClaimsWithoutVerification`) when SSO is unreachable. It trusts unverified claims — do not rely on it for real security; be aware when touching ZZS auth.

### Inter-service communication
- **Synchronous (SSO):** MUP/ZZS → SSO token validation (above).
- **Asynchronous events, best-effort:** MUP → ZZS domain events. `backend/mup-gradjani/internal/integration/zzs_client.go` POSTs `IntegrationEvent`s to `{ZZS_BASE_URL}/api/integration/mup-events` in a **goroutine that swallows errors**, so ZZS downtime never breaks MUP. ZZS receives them in `handlers/integration_handler.go` (that endpoint is intentionally unauthenticated).
- **Synchronous data pull (ZZS → MUP):** ZZS pulls aggregated, non-personal data from MUP via `backend/zzs-statistika/internal/integration/mup_client.go` (`MUPClient`), forwarding the analyst's Bearer token. MUP exposes `GET /api/integration/{violations,crime,residence}` and receives final reports at `POST /api/integration/reports` (handlers in `backend/mup-gradjani/internal/api/handlers/integration_handler.go`, backed by `postgres_stats_repository.go` + `postgres_zzs_report_repository.go`). Violations/crime come from MUP-owned source tables `mup_traffic_violations`/`mup_crime_records`; residence is aggregated from `citizens`. ZZS import services (`violation_service.go`) call the client and persist snapshots; `analytics_service.go` `SendReportToMUP` pushes the report and records a `SENT`/`FAILED` dispatch.
- The three services still never import each other's Go code — coupling is HTTP/JSON only.

## Frontend architecture (`frontend/src/`)

- **Routing:** `react-router-dom` v7 `createBrowserRouter` defined centrally in `app/router.tsx`: public `/login`,`/register` → `ProtectedRoute` guard → `Layout` shell → feature pages. MUP pages in `pages/`, ZZS pages in `admin/pages/` (routed under `/zzs*`), auth pages in `auth/pages/`.
- **State:** no Redux/Zustand/React Query. Only global store is `AuthContext` (`auth/context/AuthContext.tsx`) holding `user`, `accessToken`, and a `hydrated` flag; it mirrors `localStorage`. The active `service` ('MUP'|'ZZS') is **derived strictly from the user's role** (`ZZS_ANALYST` → ZZS, else MUP) — there is no manual switching. Each page fetches its own data with `useEffect`/`useState`.
- **API layer:** `api/http.ts` `createHttpClient(baseURL)` builds an axios instance that injects the bearer token and does **single-flight refresh-on-401** against SSO `/auth/refresh` (retry once, else `hardLogout`). Per-service modules `api/sso.api.ts` (bare client, no interceptors), `api/mup.api.ts`, `api/zzs.api.ts`. Base URLs from `config/env.ts` (`VITE_SSO_API`/`VITE_MUP_API`/`VITE_ZZS_API`). Components never call axios directly.
- **RBAC (strict role/service separation):** enforced in `auth/components/ProtectedRoute.tsx` — `ZZS_ANALYST` only `/zzs*`; `MUP_OFFICER` never `/zzs*`; `CITIZEN` gets MUP pages plus only `/zzs/survey-respond`. `components/Layout.tsx` picks the nav set by role and filters `officerOnly`/`citizenOnly` items. There is no service switcher (removed).
- **Business rules:** the MUP request state machine (statuses, fees, `canPay`/`canApprove`/`canDownloadCertificate` predicates) is centralized client-side in `shared/utils/requestWorkflow.ts`.
- **Styling:** plain hand-written CSS with CSS custom properties in `styles/` (`global.css` design tokens, `layout.css`, `dashboard.css`, `login.css`). No Tailwind/CSS-modules/component library.
- **No i18n** — all text is hard-coded Serbian (Latin). Only locale usage is `toLocaleString('sr-RS')`.

## Gotchas / known inconsistencies

- **Tests are scaffolded but empty.** Vitest + Playwright + Testing Library are configured, but there are no `*.test.tsx`/`*.spec.ts` files and no `*_test.go`. `run_e2e.ps1` is the real integration check.
- **`init.sql` defines the ZZS tables twice** (a merge artifact). Because of `CREATE TABLE IF NOT EXISTS`, the first definition wins and the second is silently ignored — the two blocks differ in column types / FK `ON DELETE` rules, so trust the first. Schema changes require `docker compose down -v` to take effect.
- **Duplicate configs:** active `vite.config.ts` vs near-empty `vite.config.js`; `src/shims.d.ts` vs `src/types/shims.d.ts`.
- **Env var naming mismatch:** compose injects `VITE_API_URL`, but `frontend/.env` / `config/env.ts` use `VITE_SSO_API`/`VITE_MUP_API`/`VITE_ZZS_API`. Prefer the latter when configuring the frontend.

## Working Rules

Before making any code changes:

- Read all files relevant to the requested task.
- Search the entire repository for existing implementations before creating new code.
- Prefer extending existing code over introducing new abstractions.
- Do not duplicate business logic.
- Do not introduce new libraries, frameworks, patterns, or architectural changes unless explicitly requested.
- Preserve the existing project structure, naming conventions, and coding style.
- Reuse existing services, repositories, handlers, utilities, types, and components whenever possible.
- If similar functionality already exists, modify or extend it instead of creating another implementation.
- When unsure, ask for clarification instead of making architectural assumptions.

For every implementation:

1. Analyze first.
2. Explain the implementation plan.
3. Wait for confirmation if the change is significant.
4. Implement the smallest possible change.
5. Do not modify unrelated files.
6. Keep backward compatibility whenever possible.

Never:

- Refactor large parts of the project without being asked.
- Rename files or folders unless explicitly requested.
- Replace existing implementations with completely new ones if the current architecture already supports the feature.
- Add code that is not necessary for the requested functionality.

Always treat the existing codebase as the source of truth.

## Code Search Policy

Before writing any new code you must:

- Search the repository for similar implementations.
- Search for existing interfaces.
- Search for existing DTOs and models.
- Search for existing utility functions.
- Search for existing API endpoints.
- Search for existing React components.

Only create new code if no suitable implementation already exists.