# Performances et améliorations

## 1. Pagination de `GET /ads`

**Constat** : la route renvoie toutes les annonces, sans limite, sur l'endpoint le plus sollicité.

**Pistes**
- pagination par curseur (`WHERE id > $cursor LIMIT n`) plutôt que `OFFSET`, qui relit toutes les lignes précédentes ;
- `limit` (défaut 20, max 100), `cursor` et `next_cursor` dans la réponse ;
- à annoncer aux clients : la liste ne sera plus complète par défaut.

## 2. Idempotence de l'import

**Constat** : si la réponse est perdue après le commit, un retry crée des doublons.

**Fait** : insertion multiligne en une seule requête, dans une transaction (tout ou rien).

**Pistes**
- en-tête `Idempotency-Key` envoyé par le client, identique à chaque retry ;
- table `import_requests (owner_id, idempotency_key, ad_ids)` avec clé primaire `(owner_id, idempotency_key)`, sans colonne ajoutée sur `ads` ;
- `INSERT ... ON CONFLICT DO NOTHING` dans la même transaction : en cas de conflit, renvoyer les `ad_ids` déjà créés.

## 3. Index de recherche

**Constat** : les filtres de `GET /ads` font un parcours complet de la table.

**Fait**
- index `(user_id, created_at)` pour le quota (migration 003) ;
- `user_id` comparé en `uuid` (et non `::text`) : l'index sert aussi le filtre de `GET /ads`.

**Pistes**
- index `pg_trgm` sur `title` pour `ILIKE '%...%'`.

## 4. Cache des usernames

**Constat** : `GET /ads/{id}` appelle users-api à chaque lecture.

**Piste** : cache en mémoire avec TTL court, protégé contre les accès concurrents.

## 5. Username dans `GET /ads`

**Constat** : absent de la liste. L'ajouter coûterait un appel à users-api par annonce (N+1). Volumétrie à vérifier avant.

**Pistes** : pagination d'abord, appels parallèles limités, cache, endpoint batch côté users-api.

## 6. Robustesse

**Constat** : la taille des requêtes n'est pas limitée.

**Piste** : `http.MaxBytesReader` dans `decodeBody` et nombre maximum d'annonces par import.
