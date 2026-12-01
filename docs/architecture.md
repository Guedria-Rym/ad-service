# Architecture

```
ads/internal/cmd/ads-api/
├── main.go      # wiring: config → DAO → usecases → router → server
├── http/        # handlers, JSON DTOs, router, error catalog (problems.go)
├── usecase/     # business logic, one function per use case
├── domain/      # Ad, AdID, UserID
└── dao/         # Store / DAO / Tx interfaces + sentinel errors
    ├── mock/    # testify mock
    └── postgres/  # SQL implementation + migrations
common/          # httpserver, middleware (auth), problem (RFC 9457), model
users/           # identity service client (read-only)
```

**Usecase**: exported func type + private struct holding the dependencies + constructor.
```go
type GetAdByIDFunc func(ctx context.Context, id domain.AdID) (domain.Ad, error)
type getAdByID struct{ adDAO adsdao.DAO }

func NewGetAdByIDFunc(adDAO adsdao.DAO) GetAdByIDFunc {
    return getAdByID{adDAO: adDAO}.getAdByID
}
```
The handler only depends on the func type, which lets tests replace it with a closure.

**DAO**: `DAO` and `Tx` embed `Store`. `postgres.DAO` serves both as the pool and as a transaction (`runner()`). Errors: `ErrNotFound`, `ErrUnknownOwner`.

**HTTP errors**: RFC 9457 format through `common/problem`. `ErrNotFound` → 404, `ErrUnknownOwner` → 400, `ErrQuotaExceeded` → 429, anything else → 500 (`problem.WriteInternal`, which logs without exposing).

**Concurrency**: one goroutine per request. Usecases are immutable, so they are shared without locks. The quota is protected by a transaction + a per-user Postgres advisory lock.
