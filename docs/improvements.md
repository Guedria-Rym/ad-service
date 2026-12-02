# Performance and improvements

## 1. Pagination of `GET /ads`

**Finding**: the route returns every ad, without limit, on the most heavily used endpoint.

**Leads**
- cursor pagination (`WHERE id > $cursor LIMIT n`) rather than `OFFSET`, which rereads every previous row;
- `limit` (default 20, max 100), `cursor` and `next_cursor` in the response;
- to announce to clients: the list will no longer be complete by default.

## 2. Import idempotency

**Finding**: if the response is lost after the commit, a retry creates duplicates.

**Done**: multi-row insert in a single statement, inside a transaction (all or nothing).

**Leads**
- `Idempotency-Key` header sent by the client, identical on every retry;
- `import_requests (owner_id, idempotency_key, ad_ids)` table with primary key `(owner_id, idempotency_key)`, without adding a column to `ads`;
- `INSERT ... ON CONFLICT DO NOTHING` in the same transaction: on conflict, return the `ad_ids` already created.

## 3. Search indexes

**Finding**: the filters of `GET /ads` scan the whole table.

**Done**
- `(user_id, created_at)` index for the quota (migration 003);
- `user_id` compared as a `uuid` (not `::text`): the index also serves the filter of `GET /ads`.

**Leads**
- `pg_trgm` index on `title` for `ILIKE '%...%'`.

## 4. Username cache

**Finding**: `GET /ads/{id}` calls users-api on every read.

**Lead**: in-memory cache with a short TTL, protected against concurrent access.

## 5. Username in `GET /ads`

**Finding**: missing from the list. Adding it would cost one users-api call per ad (N+1). Data volume to check first.

**Leads**: pagination first, bounded parallel calls, cache, batch endpoint on the users-api side.

## 6. `price` column in the database

**Finding**: the database still stores `price_cents` (integer). The API converts to euros on every read and write.

**Done**: `price` exposed in the API, `price_cents` deprecated, conversion without float.

**Leads**
- keeping `price_cents` in the database remains valid: an integer in cents avoids rounding errors;
- if a `price` column is wanted, first assess the data volume and the migration duration;
- migration in several steps, without downtime

## 7. Robustness

**Finding**: request size is not limited.

**Lead**: `http.MaxBytesReader` in `decodeBody` and a maximum number of ads per import.
