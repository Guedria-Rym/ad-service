---
name: ads-architecture
description: Explique l'architecture du service Go ads-api (couches http → usecase → dao → postgres, domain, common, client users) et les conventions à suivre pour ajouter un endpoint, un usecase ou une méthode DAO.
---

# Architecture du projet ad-service

API HTTP en Go (1.26, stdlib `net/http`, pas de framework) autour d'un domaine unique : les **annonces** (*ads*).
Module Go : `github.mpi-internal.com/leboncoin/backend-hiring-assessment`.

## Périmètre et règles de propriété

| Dossier    | Rôle                                              | Modifiable ? |
|------------|---------------------------------------------------|--------------|
| `ads/`     | Le service ads-api (notre périmètre)              | Oui          |
| `common/`  | Code partagé entre services                       | Oui          |
| `users/`   | Client + faux service d'identité (users-api)      | **Non**, ne jamais modifier |

Contexte de charge : beaucoup plus de lectures que d'écritures. Les endpoints de lecture (`GET /ads`, `GET /ads/{id}`) sont sous forte charge.

## Vue d'ensemble

```
ad-service/
├── ads/internal/cmd/ads-api/
│   ├── main.go          # composition root : config → DAO → usecases → router → serveur
│   ├── config.go        # Config lue depuis l'env (HTTP_ADDR, DATABASE_URL, IDENTITY_URL, IDENTITY_TIMEOUT)
│   ├── Dockerfile
│   ├── specs/openapi.yaml   # contrat de l'API, à tenir à jour
│   ├── http/            # couche transport : handlers, DTO JSON, router
│   ├── usecase/         # logique métier, une fonction par cas d'usage
│   ├── domain/          # entités métier (Ad, AdID, UserID)
│   └── dao/             # interfaces de persistance + erreurs sentinelles
│       ├── mock/        # mock testify de dao.DAO
│       └── postgres/    # implémentation PostgreSQL + migrations SQL
├── common/
│   ├── httpserver/      # Run() : serveur HTTP avec arrêt gracieux (SIGINT/SIGTERM)
│   ├── middleware/      # RequireAuth + UserIDFromRequest
│   └── model/           # UserID partagé
├── users/
│   ├── pkg/client.go    # interface UserClient + type User
│   ├── pkg/api/         # implémentation HTTP du client (GET /v1/users/{id})
│   ├── pkg/mock/        # mock du client
│   └── internal/cmd/users-api/  # faux service d'identité (port 8081, utilisateurs en dur)
└── docker-compose.yml   # postgres:16 + ads-api (users-api commenté)
```

## Flux d'une requête

```
HTTP request
  → common/middleware.RequireAuth   (routes d'écriture uniquement)
  → http/handlerXxx                 décode la requête, mappe vers usecase.XxxRequest
  → usecase.XxxFunc                 logique métier, wrap des erreurs avec %w
  → dao.DAO (interface)             contrat de persistance
  → dao/postgres.DAO                SQL via database/sql + driver pgx
```

Les dépendances vont **uniquement vers l'intérieur** : `http` → `usecase` → `dao` → `domain`. `domain` ne dépend de rien (sauf `common/model`). `postgres` implémente `dao`, et seul `main.go` le connaît.

## Les couches en détail

### `domain/`
Structs métier pures, sans tags JSON ni SQL. `Ad{ID, Title, Price (centimes), PhotoURL, UserID, CreatedAt}`. `UserID` est un alias de `common/model.UserID` (string, UUID).

### `dao/`
- `dao.go` définit trois interfaces :
  - `Store` : les opérations (`CreateAd`, `GetAdByID`, `SearchAds`).
  - `DAO` : `Store` + `Begin(ctx) (Tx, error)`.
  - `Tx` : `Store` + `Commit()` / `Rollback()`. `defer func() { _ = tx.Rollback() }()` est sûr après un commit.
- Les requêtes DAO ont leurs propres structs (`CreateAdRequest`, `SearchAdsRequest`), distinctes de celles des usecases.
- Erreurs sentinelles : `ErrNotFound`, `ErrUnknownOwner` (type `sentinelError` string constant). Les couches supérieures les testent avec `errors.Is`.

### `dao/postgres/`
- `DAO{db *sql.DB, tx *sql.Tx}` : la même struct sert pour le pool et pour une transaction. `runner()` renvoie `tx` s'il existe, sinon `db`, donc chaque méthode marche dans les deux cas. Pas de transactions imbriquées.
- Colonnes centralisées dans `adColumns` et lues par `scanAd`. `sql.ErrNoRows` est traduit en `dao.ErrNotFound`, l'erreur PG `23503` (FK) en `ErrUnknownOwner`.
- Filtres optionnels écrits en SQL (`$1 = '' OR ...`) plutôt que construits dynamiquement.
- Migrations : `migrations/NNN_*.sql`, montées dans `/docker-entrypoint-initdb.d` (exécutées uniquement à la création du volume). Table `ads(id BIGSERIAL, title, price_cents BIGINT, photo_url, user_id UUID, created_at TIMESTAMPTZ)`.

### `usecase/`
Pattern **fonction-type + struct privée + constructeur** :

```go
type (
    GetAdByIDFunc func(ctx context.Context, id domain.AdID) (domain.Ad, error)
    getAdByID struct{ adDAO adsdao.DAO }
)

func NewGetAdByIDFunc(adDAO adsdao.DAO) GetAdByIDFunc {
    return getAdByID{adDAO: adDAO}.getAdByID
}
```

- Le handler ne dépend que de la fonction (`XxxFunc`), ce qui permet de passer une simple closure dans les tests HTTP.
- Les erreurs sont wrappées avec du contexte : `fmt.Errorf("unable to ...: %w", err)`.
- Les dépendances externes (DAO, client users...) sont injectées dans la struct par le constructeur.

### `http/`
- `router.go` : `Usecases` regroupe les `XxxFunc`. `NewRouter` déclare les routes avec la syntaxe Go 1.22+ (`"GET /ads/{adID}"`).
- Un fichier par endpoint (`get_ad.go`, `create_ad.go`...) qui contient le DTO de requête/réponse (tags JSON), son mapper (`adToGetAdResponse`) et `handlerXxx(uc) http.HandlerFunc`.
- `request.go` : helpers `adIDFromURL` (via `r.PathValue`) et `decodeBody` (`DisallowUnknownFields`).
- Mapping des erreurs vers les statuts HTTP dans le handler (`dao.ErrNotFound` → 404, le reste → 500).
- Utilisateur authentifié : `middleware.UserIDFromRequest(r)`. Ne pas utiliser `UserIDFromHeader`, qui est déprécié.

### `common/`
- `middleware.RequireAuth` : rejette avec 401 si l'en-tête `Authorization` est vide, sinon place le `UserID` dans le contexte. L'authentification est fictive : l'en-tête contient directement l'UUID de l'utilisateur.
- `httpserver.Run` : `ReadHeaderTimeout` de 5 s, arrêt gracieux de 5 s.

### `users/` (lecture seule)
- `pkg.UserClient` : `GetUserByID`, `ListUsers`, qui renvoient `pkg.User{UserID, Nickname}`.
- Implémentation : `api.NewClient(baseURL, timeout)`. Renvoie `api.ErrNotFound` sur 404.
- `config.go` expose déjà `IdentityURL` / `IdentityTimeout` pour le construire dans `main.go`.
- Le service users-api est commenté dans `docker-compose.yml`. On le lance à la main avec `go run ./users/internal/cmd/users-api`.

## Recettes

### Ajouter un endpoint de bout en bout
1. **DAO** : ajouter la méthode à l'interface `Store` dans `dao/dao.go` (et une erreur sentinelle si besoin).
2. **Postgres** : l'implémenter dans `dao/postgres/postgres.go` via `d.runner()`, et la tester avec `sqlmock` dans `postgres_test.go`.
3. **Mock** : ajouter la méthode à `dao/mock/mock.go`, sinon le mock ne satisfait plus `dao.DAO` et la compilation échoue.
4. **Usecase** : créer `usecase/<action>.go` en suivant le pattern Func + struct + `NewXxxFunc`, avec le test `<action>_test.go` (package `usecase_test`, `mockdao.New(t)`).
5. **HTTP** : créer `http/<action>.go` (DTO + handler), ajouter le champ dans `Usecases`, déclarer la route dans `NewRouter` (avec `RequireAuth` si c'est une écriture), puis le test `<action>_test.go` avec `httptest`.
6. **Wiring** : brancher `usecase.NewXxxFunc(...)` dans `main.go`.
7. **Contrat** : mettre à jour `specs/openapi.yaml` (et la table API du `README.md`).
8. **Schéma** : si la base change, créer une nouvelle migration `NNN_*.sql` sans modifier les anciennes.

### Utiliser une transaction dans un usecase
```go
tx, err := uc.adDAO.Begin(ctx)
if err != nil { return ..., err }
defer func() { _ = tx.Rollback() }()
// ... appels sur tx (tx implémente Store)
return ..., tx.Commit()
```

## Tests

- `go test ./...` depuis `ad-service/`.
- Bibliothèques : `testify` (`assert`, `require`, `mock`) et `go-sqlmock` pour la couche postgres.
- Usecases : mock DAO testify (`mockdao.New(t)` vérifie automatiquement les attentes en fin de test).
- Handlers : tests en package interne `http`, avec un `httptest.Server` et une closure à la place du usecase.

## Lancer en local

```bash
docker compose up -d        # postgres (schéma + seed) + ads-api sur :8080
curl -s localhost:8080/health
```
Les collections Postman sont dans `../postman/` (à la racine du workspace).
