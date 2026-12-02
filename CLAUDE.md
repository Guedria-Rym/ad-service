# ad-service

HTTP API in Go 1.26 (stdlib `net/http`) around **ads**.

- What the app does (routes, business rules): [docs/domain.md](docs/domain.md)
- How it is built (layers, patterns): [docs/architecture.md](docs/architecture.md)
- Add an endpoint: skill `/add-endpoint`

## Rules
- Dependencies point inward only: `http` → `usecase` → `dao` → `domain`.
- HTTP errors go through `common/problem`, never a bare `WriteHeader(4xx/5xx)`, never an exposed internal error.
- Authenticated user: `middleware.UserIDFromRequest(r)`.
- Any change to the API contract is reflected in `ads/internal/cmd/ads-api/specs/openapi.yaml`.
