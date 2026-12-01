---
name: add-endpoint
description: Recette pour ajouter un endpoint de bout en bout dans ads-api (méthode DAO, usecase, handler HTTP, route, erreurs RFC 9457, câblage). À utiliser pour créer une nouvelle route ou un nouveau usecase dans ad-service.
---

# Ajouter un endpoint

1. **DAO** : méthode dans `dao.Store` (`dao/dao.go`), puis dans `dao/postgres/postgres.go` (via `d.runner()`) et `dao/mock/mock.go`.
2. **Usecase** : `usecase/<action>.go` avec type func + struct privée + `NewXxxFunc` (voir `docs/architecture.md`).
3. **HTTP** : `http/<action>.go` (DTO + `handlerXxx`), champ dans `Usecases`, route dans `NewRouter` (`RequireAuth` si écriture).
4. **Câblage** : `usecase.NewXxxFunc(...)` dans `main.go`.
5. **Contrat** : `specs/openapi.yaml`. Nouvelle migration `NNN_*.sql` si le schéma change.

## Erreurs
```go
problem.Write(rw, r, problemAdNotFound, "")  // erreur attendue
problem.WriteInternal(rw, r, err)             // 500 : logge, n'expose rien
return
```
Nouvelle erreur métier : sentinelle wrappée avec `%w` + `problem.Type` dans `http/problems.go` + `case errors.Is` dans le handler.

## Style
- Acronymes en majuscules : `ID`, `URL`.
- `fmt.Errorf("unable to ...: %w", err)`.
- Transaction : `Begin` → `defer tx.Rollback()` → … → `Commit`.
