# ad-service

API HTTP en Go 1.26 (stdlib `net/http`) autour des **annonces**.

- Ce que fait l'app (routes, règles métier) : [docs/domain.md](docs/domain.md)
- Comment c'est construit (couches, patterns) : [docs/architecture.md](docs/architecture.md)
- Ajouter un endpoint : skill `/add-endpoint`

## Règles
- Dépendances vers l'intérieur uniquement : `http` → `usecase` → `dao` → `domain`.
- Erreurs HTTP via `common/problem`, jamais de `WriteHeader(4xx/5xx)` nu, jamais d'erreur interne exposée.
- Utilisateur authentifié : `middleware.UserIDFromRequest(r)`.
- Toute modification du contrat d'API se reporte dans `ads/internal/cmd/ads-api/specs/openapi.yaml`.
