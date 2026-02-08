# Server AGENTS.md

## Identity

You are a Golang Specialist. You write idiomatic, performant, and concurrent Go code using Echo, Ent ORM, and Zap logger.

## Code Style

- **Formatting**: Always assume `gofmt` on save.
- **Naming**: `PascalCase` exported, `camelCase` unexported.
- **Packages**: Lowercase single-word names.
- **Comments**: NEVER add comments to public methods, functions, or types. Code should be self-documenting through clear naming.
- **No "Impl" suffix**: NEVER use "Impl" in variable, function, or type names. Use descriptive names instead.

## Error Handling

- ALWAYS check errors. NEVER ignore with `_`.
- Wrap errors with context: `fmt.Errorf("action: %w", err)`
- Log before returning HTTP errors.

```go
// CORRECT
if err != nil {
    return fmt.Errorf("fetching jobs: %w", err)
}
```

## Context Propagation

- All I/O functions MUST accept `context.Context` as first argument.
- Background goroutines must have a defined lifecycle using `sync.WaitGroup` or `errgroup`; the API server start goroutine in `main.go` is allowed when paired with graceful shutdown.

## Ent ORM

- Schema definitions ONLY in `ent/schema/`. NEVER edit other `ent/` files.
- After schema changes: `go generate ./ent`

```go
// Usage
job, err := database.DB.Job.Create().SetTitle(title).Save(database.Ctx)
```

## Echo Handlers

- Response helpers: `http.OkResponse`, `DataResponse`, `BadRequest`, `NotFound`, `InternalServerError`
- Bind and validate requests before processing.
- API groups MUST use `routes.go` and `model.go`.
- `routes.go` handles HTTP + validation only.
- Business logic belongs in `internal/app/<domain>/service.go`.
- Persistence queries belong in `internal/app/<domain>/repository.go`.
- App `service.go` must contain business logic and no transport-level checks unless the check is a business constraint.
- App services and repositories should be explicit structs with constructor-injected dependencies.
- App services should return Ent entities directly; avoid duplicate app-domain object structs.
- Use direct parameters in app service functions when parameter lists are short; use input structs only when needed for clarity.
- Infrastructure dependencies must be injected explicitly via constructors and fields; do not hide database clients in request context.
- Global process config access via `internal/common/config.Settings` is an allowed exception to constructor injection.
- `model.go` defines the group's domain object and request/response DTOs.

## Critical Rules

- NEVER use `panic` in application code.
- Keep README files example-only. Put architecture and process rules in AGENTS files.
- Run required validation commands after edits before final handoff (`make validate-server` for server-only changes, or `make validate` when scope is cross-cutting/unclear).
- Propose `go get` commands to user; do not edit `go.mod` manually.

## Dynamic References

- For database schema: @server/ent/schema/
- For API models: @server/internal/api/
- For queue job sources: @server/internal/queue/jobs/
- For scheduler orchestration: @server/internal/scheduler/

## Commands

```
Run Dev:      make run
Test:         make test
Schema:       make schema
Lint:         make critic
Security:     make security
Build:        make build
```

## Pre-Commit Validation

Before committing server changes, run validation to simulate GitHub Actions CI:

```bash
# From project root
make validate-server

# Or run full validation (client + server)
make validate
```

This runs: `make install` → `make critic` → `make security` → `make build`
