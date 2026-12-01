# Ce que fait l'app

Contrat détaillé : `ads/internal/cmd/ads-api/specs/openapi.yaml`.

| Route                | Auth | Rôle |
|----------------------|------|------|
| `GET /ads`           | non  | Recherche (`title`, `user_id`, `min/max_price` en euros, `min/max_price_cents` déprécié), sans pagination |
| `GET /ads/{id}`      | non  | Une annonce + `username` du propriétaire (users-api) |
| `POST /ads`          | oui  | Création, quota de 5 annonces / 24 h glissantes (429) |
| `POST /ads/import`   | oui  | Création en masse, tout ou rien, hors quota |
| `DELETE /ads/{id}`   | oui  | Suppression, sans contrôle de propriétaire (à valider PO) |

Règles :
- **Auth fictive** : `Authorization` contient l'UUID de l'utilisateur, qui devient le propriétaire. UUID inconnu → 400 `unknown-owner`.
- **Prix** : `price` (euros, 2 décimales max) et `price_cents` (déprécié). Si les deux sont envoyés, ils doivent correspondre. Stocké en centimes.
- **Username** : si users-api échoue, l'annonce est renvoyée avec `username: null`.
- **Quota** : compte aussi les annonces importées.
