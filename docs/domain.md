# What the app does

Detailed contract: `ads/internal/cmd/ads-api/specs/openapi.yaml`.

| Route                | Auth | Role |
|----------------------|------|------|
| `GET /ads`           | no   | Search (`title`, `user_id`, `min/max_price` in euros, `min/max_price_cents` deprecated), no pagination |
| `GET /ads/{id}`      | no   | One ad + its owner's `username` (users-api) |
| `POST /ads`          | yes  | Creation, quota of 5 ads / rolling 24 h (429) |
| `POST /ads/import`   | yes  | Bulk creation, all or nothing, outside the quota |
| `DELETE /ads/{id}`   | yes  | Deletion, by the owner only (403 otherwise) |

Rules:
- **Fake auth**: `Authorization` holds the user's UUID, who becomes the owner. Unknown UUID → 400 `unknown-owner`.
- **Price**: `price` (euros, at most 2 decimals) and `price_cents` (deprecated). If both are sent, they must match. Stored in cents.
- **Username**: if users-api fails, the ad is returned with `username: null`.
- **Quota**: imported ads count too.
