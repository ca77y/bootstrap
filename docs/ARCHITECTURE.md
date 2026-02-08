# Bootstrap Architecture

**Status**: Active
**Last Updated**: 2026-02-08
**Backend**: Go (Echo, Ent, River, gocron, Genkit)
**Frontend**: React 19 + TypeScript (Vite, TanStack Router, TanStack Query, Clerk)

---

## 1. Overview

Bootstrap is a monorepo with a Go API (`server/`) and a React client (`client/`).

The backend is the system of record for authentication, persistence, and business logic. The frontend is a UI layer and currently serves as a scaffold plus toolkit playground.

Architecture style:
- Bootstrap loosely follows a clean architecture pattern.
- `internal/api` owns HTTP transport concerns (`routes.go`, `model.go`, request/response mapping).
- `internal/app` owns domain/application services and repository contracts.
- `internal/common` owns infrastructure adapters and cross-cutting concerns.

Current clean-architecture alignment:
- Strong alignment:
  - API routing/DTO separation by group (`routes.go` + `model.go`).
  - App-service boundary separated from API handlers.
  - Repository interface abstraction in app layer.
- Intentional pragmatic deviations:
  - Ent entities are used directly in app services.
  - Some external provider coupling remains in app auth service.
  - Global configuration is accessed through `config.Settings`.
  - Service wiring still occurs in `server/internal/api/routes.go` instead of only in `server/main.go`.

Current implemented domain scope is user identity + poem generation:
- Authenticated user resolution from Clerk token.
- On-demand user upsert into PostgreSQL.
- LLM-backed poem generation via Genkit + Google GenAI.

## 2. Repository Structure

| Path | Responsibility |
| --- | --- |
| [`server/main.go`](../server/main.go) | Process bootstrap, dependency wiring, startup/shutdown lifecycle |
| [`server/internal/api/`](../server/internal/api) | HTTP transport layer and route composition |
| [`server/internal/app/`](../server/internal/app) | Domain services and repositories |
| [`server/internal/common/`](../server/internal/common) | Cross-cutting infrastructure (config, DB, auth middleware, logging, LLM runtime) |
| [`server/internal/queue/`](../server/internal/queue) | River queue client, job args, workers |
| [`server/internal/scheduler/`](../server/internal/scheduler) | gocron scheduler and job generation |
| [`server/ent/schema/`](../server/ent/schema) | Ent schema source of truth |
| [`server/prompts/`](../server/prompts) | Genkit prompt templates |
| [`client/src/`](../client/src) | App routes, pages, hooks, UI components, local state |
| [`docs/`](.) | Product, roadmap, architecture, and implementation docs |

## 3. Runtime Architecture

```mermaid
graph TD
  Browser[Browser Client] --> Clerk[Clerk Auth]
  Browser --> FE[React App]
  FE --> API[Echo API]
  API --> Auth[Auth Service]
  Auth --> Clerk
  API --> UserService[User Service]
  UserService --> EntRepo[Ent Repository]
  EntRepo --> Postgres[(PostgreSQL)]
  UserService --> LLM[Genkit Runtime]
  LLM --> GoogleAI[Google GenAI]
  Scheduler[gocron Scheduler] --> Queue[River Queue]
  Queue --> Worker[Heartbeat Worker]
  Worker --> Log[Zap Logger]
  Queue --> Postgres
```

Core behavior:
- API and DB are required for server startup.
- LLM runtime is optional; server continues if API key is missing.
- Queue and scheduler are feature-flagged through config.

## 4. Request and Auth Flow

```mermaid
sequenceDiagram
  participant C as Client
  participant E as Echo Middleware
  participant A as Auth Service
  participant K as Clerk
  participant U as User Service
  participant R as Ent Repository
  participant D as PostgreSQL
  participant L as LLM Runtime

  C->>E: POST /api/v1/users/me/poem (Bearer token)
  E->>A: GetOrCreateCurrentUser(token)
  A->>K: Verify JWT and fetch user profile
  A->>U: GetByEmail or Create
  U->>R: Query or insert user
  R->>D: Read or write user row
  E->>U: Poem(currentUser)
  U->>L: Generate("llm/user_poem", input)
  L-->>E: poem text
  E-->>C: 200 { data: { poem } }
```

Related routes:
- `GET /health` (unprotected)
- `GET /api/v1/users/me` (protected)
- `POST /api/v1/users/me/poem` (protected)

See [`server/internal/api/routes.go`](../server/internal/api/routes.go) and [`server/internal/api/user/routes.go`](../server/internal/api/user/routes.go).

## 5. Backend Design

### 5.1 HTTP Layer

- Echo is configured with CORS, panic recovery, and environment-specific request logging.
- API response shape is standardized:
  - success with data: `{ "data": ... }`
  - success health: `{ "ok": true }`
  - failures: `{ "error": "..." }`
- Route handlers and middleware use helpers from `internal/common/http/errors.go`.
- Echo `HTTPErrorHandler` is wired to `internal/common/http.ErrorHandler` for unhandled route errors.

See [`server/internal/common/http/response.go`](../server/internal/common/http/response.go) and [`server/internal/common/http/errors.go`](../server/internal/common/http/errors.go).

### 5.2 App Services

- [`server/internal/app/auth/service.go`](../server/internal/app/auth/service.go)
  - validates session token.
  - verifies JWT via Clerk JWKS.
  - fetches Clerk user and upserts local `UserEntity`.
- [`server/internal/app/user/service.go`](../server/internal/app/user/service.go)
  - user CRUD delegation to repository.
  - poem generation orchestration.

### 5.3 Persistence

- Ent client is initialized at startup.
- Schema migration runs on boot.
- Current entity model is `UserEntity`.

See [`server/ent/schema/user.go`](../server/ent/schema/user.go).

### 5.4 LLM Runtime

- Genkit initializes once per process with Google GenAI plugin.
- Prompt files are loaded from `server/prompts`.
- Generation enforces non-empty output after whitespace normalization.

See [`server/internal/common/llmruntime/runtime.go`](../server/internal/common/llmruntime/runtime.go) and [`server/prompts/user_poem.prompt`](../server/prompts/user_poem.prompt).

### 5.5 Queue + Scheduler

- River queue starts only when `QUEUE__ENABLED=true`.
- Scheduler starts only when `SCHEDULER__ENABLED=true`.
- Current scheduled workload emits heartbeat jobs to queue.
- Queue and scheduler conventions:
  - Job argument contracts live in `server/internal/queue/jobs/`.
  - Worker handlers live in `server/internal/queue/workers/`.
  - Scheduler job registration lives in `server/internal/scheduler/jobs.go`.
  - Scheduler tasks should enqueue work and avoid embedding heavy business logic.
  - Workers must be idempotent and safe to retry.

See:
- [`server/internal/queue/client.go`](../server/internal/queue/client.go)
- [`server/internal/queue/jobs/heartbeat.go`](../server/internal/queue/jobs/heartbeat.go)
- [`server/internal/queue/workers/heartbeat.go`](../server/internal/queue/workers/heartbeat.go)
- [`server/internal/scheduler/jobs.go`](../server/internal/scheduler/jobs.go)

## 6. Frontend Design

- App bootstrap in [`client/src/main.tsx`](../client/src/main.tsx):
  - `ClerkProvider`
  - `QueryClientProvider`
  - router provider
- Routing in [`client/src/router.tsx`](../client/src/router.tsx):
  - `/` home page
  - `/toolkit` examples page
- UI is currently scaffold/demo oriented:
  - auth controls (Clerk)
  - query + cache flow demo
  - Zustand local-global state demo

Important current state:
- Toolkit poem ideas are loaded from backend endpoint `POST /api/v1/users/me/poem` via TanStack Query.
- Client API calls resolve backend base URL from `VITE_API_BASE_URL` with a localhost fallback for local development.

## 7. Configuration

Server configuration is loaded once into global `config.Settings` via `godotenv` + `caarlos0/env`.

See [`server/internal/common/config/settings.go`](../server/internal/common/config/settings.go).

| Scope | Keys |
| --- | --- |
| Base | `ENVIRONMENT`, `API_PORT`, `LOG_LEVEL` |
| Auth | `AUTH__CLERK_SECRET_KEY`, `AUTH__CLERK_PUBLISHABLE_KEY` |
| Datastore | `DATASTORES__DATABASE_URL` |
| Services | `SERVICES__GOOGLE_GENAI_API_KEY` |
| LLM | `LLM__SMALL_MODEL_NAME`, `LLM__LARGE_MODEL_NAME` |
| Queue | `QUEUE__ENABLED`, `QUEUE__WORKER_COUNT`, `QUEUE__JOB_TIMEOUT` |
| Scheduler | `SCHEDULER__ENABLED`, `SCHEDULER__HEARTBEAT_EVERY`, `SCHEDULER__TASK_TIMEOUT` |
| Lifecycle | `LIFECYCLE__WORKER_SHUTDOWN_TIMEOUT`, `LIFECYCLE__API_SHUTDOWN_TIMEOUT` |

Client environment:
- `VITE_CLERK_PUBLISHABLE_KEY` is required at runtime.

## 8. Data Model and Contracts

`UserEntity` fields:
- `id` (UUID)
- `email` (unique)
- `firstName` (optional)
- `lastName` (optional)
- `createdAt`, `updatedAt`, `deletedAt`

HTTP contracts:
- `GET /api/v1/users/me` returns user metadata.
- `POST /api/v1/users/me/poem` returns poem text payload.
- Both protected endpoints rely on middleware-injected current user context.

## 9. Process Lifecycle

Startup sequence:
1. Load global config.
2. Initialize logging.
3. Configure Clerk secret key.
4. Connect DB and run Ent migrations.
5. Initialize optional LLM runtime.
6. Initialize optional queue.
7. Initialize optional scheduler and jobs.
8. Register routes and start Echo server.

Shutdown sequence:
1. Wait for SIGINT/SIGTERM.
2. Stop scheduler and queue with worker timeout.
3. Shutdown API server with API timeout.
4. Close DB client.

See [`server/main.go`](../server/main.go).
