# Server Map

## Directory Index

| Path                          | Purpose                                         |
| ----------------------------- | ----------------------------------------------- |
| `ent/`                        | Generated Ent ORM client and entity base classes |
| `ent/schema/`                 | Ent schema source files and shared mixins       |
| `internal/api/`               | HTTP routes and handlers                        |
| `internal/api/user/`          | User API group (`routes.go`, `model.go`)        |
| `internal/app/`               | Domain/application services                     |
| `internal/app/auth/`          | Authentication app service (`service.go`)        |
| `internal/app/user/`          | User app layer (`service.go`, `repository.go`)   |
| `internal/common/`            | Shared cross-cutting utilities                  |
| `internal/common/auth/`       | Authentication middleware helpers               |
| `internal/common/config/`     | Environment/config loading                      |
| `internal/common/database/`   | Database connection helpers                     |
| `internal/common/http/`       | HTTP response helpers                           |
| `internal/common/httputil/`   | URL/request utilities                           |
| `internal/common/llmruntime/` | LLM runtime abstractions                        |
| `internal/common/logging/`    | Logging helpers                                 |
| `internal/queue/`             | River queue client, jobs, and workers           |
| `internal/queue/jobs/`        | River job argument definitions                  |
| `internal/queue/workers/`     | River worker handlers                           |
| `internal/scheduler/`         | gocron scheduler integration                    |
| `prompts/`                    | Genkit prompt templates                         |
| `main.go`                     | Application entry point                         |

## API Routes

Base path: `/api/v1`

Discover routes in `internal/api/routes.go`.
