# Architecture

```
ads/internal/cmd/ads-api/
├── main.go      # câblage : config → DAO → usecases → router → serveur
├── http/        # handlers, DTO JSON, router, catalogue d'erreurs (problems.go)
├── usecase/     # logique métier, une fonction par cas d'usage
├── domain/      # Ad, AdID, UserID
└── dao/         # interfaces Store / DAO / Tx + erreurs sentinelles
    ├── mock/    # mock testify
    └── postgres/  # implémentation SQL + migrations
common/          # httpserver, middleware (auth), problem (RFC 9457), model
users/           # client du service d'identité (lecture seule)
```

**Usecase** : type func exporté + struct privée qui porte les dépendances + constructeur.
```go
type GetAdByIDFunc func(ctx context.Context, id domain.AdID) (domain.Ad, error)
type getAdByID struct{ adDAO adsdao.DAO }

func NewGetAdByIDFunc(adDAO adsdao.DAO) GetAdByIDFunc {
    return getAdByID{adDAO: adDAO}.getAdByID
}
```
Le handler ne dépend que du type func, ce qui permet de le remplacer par une closure en test.

**DAO** : `DAO` et `Tx` embarquent `Store`. `postgres.DAO` sert à la fois de pool et de transaction (`runner()`). Erreurs : `ErrNotFound`, `ErrUnknownOwner`.

**Erreurs HTTP** : format RFC 9457 via `common/problem`. `ErrNotFound` → 404, `ErrUnknownOwner` → 400, `ErrQuotaExceeded` → 429, le reste → 500 (`problem.WriteInternal`, qui logge sans exposer).

**Concurrence** : une goroutine par requête. Usecases immuables, donc partagés sans verrou. Le quota est protégé par une transaction + un advisory lock Postgres par utilisateur.
