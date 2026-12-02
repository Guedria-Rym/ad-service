---
name: add-endpoint
description: Recipe to add an end-to-end endpoint in ads-api (DAO method, usecase, HTTP handler, route, RFC 9457 errors, wiring). Use it to create a new route or a new usecase in ad-service.
---

# Add an endpoint

1. **DAO**: method in `dao.Store` (`dao/dao.go`), then in `dao/postgres/postgres.go` (through `d.runner()`) and `dao/mock/mock.go`.
2. **Usecase**: `usecase/<action>.go` with func type + private struct + `NewXxxFunc` (see `docs/architecture.md`).
3. **HTTP**: `http/<action>.go` (DTO + `handlerXxx`), field in `Usecases`, route in `NewRouter` (`RequireAuth` for writes).
4. **Wiring**: `usecase.NewXxxFunc(...)` in `main.go`.
5. **Contract**: `specs/openapi.yaml`. New `NNN_*.sql` migration if the schema changes.

## Errors
```go
problem.Write(rw, r, problemAdNotFound, "")  // expected error
problem.WriteInternal(rw, r, err)             // 500: logs, exposes nothing
return
```
New business error: sentinel wrapped with `%w` + `problem.Type` in `http/problems.go` + `case errors.Is` in the handler.

## Style
- Acronyms in capitals: `ID`, `URL`.
- `fmt.Errorf("unable to ...: %w", err)`.
- Transaction: `Begin` → `defer tx.Rollback()` → … → `Commit`.
