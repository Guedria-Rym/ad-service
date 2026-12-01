package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	_ "github.com/jackc/pgx/v5/stdlib"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

const adColumns = `id, title, price_cents, photo_url, user_id::text, created_at`

// DAO is a PostgreSQL-backed ad store.
type DAO struct {
	db *sql.DB
	// tx is set when the DAO is scoped to a transaction opened by WithTx.
	tx *sql.Tx
}

// queryRunner is the subset of *sql.DB and *sql.Tx the queries need.
type queryRunner interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// New opens a connection pool to the given DSN and checks that the database is reachable. The caller is responsible for calling Close.
func New(ctx context.Context, dsn string) (*DAO, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("unable to open database: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()

		return nil, fmt.Errorf("unable to reach database: %w", err)
	}

	return &DAO{db: db}, nil
}

// Close releases the connection pool.
func (d *DAO) Close() error {
	if err := d.db.Close(); err != nil {
		return fmt.Errorf("unable to close database: %w", err)
	}

	return nil
}

// runner returns the transaction the DAO is scoped to, or the connection pool.
func (d *DAO) runner() queryRunner {
	if d.tx != nil {
		return d.tx
	}

	return d.db
}

// Begin opens a transaction. Every call made on the returned Tx is part of it, and the caller must end it with Commit or Rollback.
func (d *DAO) Begin(ctx context.Context) (adsdao.Tx, error) {
	if d.tx != nil {
		return nil, errors.New("unable to open a nested transaction")
	}

	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("unable to begin transaction: %w", err)
	}

	return &DAO{db: d.db, tx: tx}, nil
}

// Commit applies every change made through the transaction.
func (d *DAO) Commit() error {
	if d.tx == nil {
		return errors.New("unable to commit outside a transaction")
	}

	if err := d.tx.Commit(); err != nil {
		return fmt.Errorf("unable to commit transaction: %w", err)
	}

	return nil
}

// Rollback discards every change made through the transaction. Calling it on an already committed transaction does nothing, so `defer func() { _ = tx.Rollback() }()` is a safe guard.
func (d *DAO) Rollback() error {
	if d.tx == nil {
		return errors.New("unable to roll back outside a transaction")
	}

	if err := d.tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
		return fmt.Errorf("unable to roll back transaction: %w", err)
	}

	return nil
}

// SearchAds returns all ads matching the filters.
//
// user_id is compared as a uuid, not cast to text, so that the index on user_id can serve the filter.
func (d *DAO) SearchAds(ctx context.Context, req adsdao.SearchAdsRequest) ([]domain.Ad, error) {
	const query = `
		SELECT ` + adColumns + `
		FROM ads
		WHERE ($1::uuid IS NULL OR user_id = $1::uuid)
		  AND ($2 = 0 OR price_cents >= $2)
		  AND ($3 = 0 OR price_cents <= $3)
		  AND ($4 = '' OR title ILIKE '%' || $4 || '%')`

	// A NULL owner means no filter on it.
	var ownerID pgtype.UUID
	if req.OwnerID != "" {
		if err := ownerID.Scan(string(req.OwnerID)); err != nil {
			// Not a uuid, so no ad can belong to it. Answer an empty list, as the former text comparison did,
			// instead of letting the uuid cast fail in the database.
			return nil, nil
		}
	}

	rows, err := d.runner().QueryContext(ctx, query,
		ownerID,
		req.MinPriceCents,
		req.MaxPriceCents,
		req.Title,
	)
	if err != nil {
		return nil, fmt.Errorf("unable to search ads: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var ads []domain.Ad
	for rows.Next() {
		var ad domain.Ad
		if err := rows.Scan(&ad.ID, &ad.Title, &ad.Price, &ad.PhotoURL, &ad.UserID, &ad.CreatedAt); err != nil {
			return nil, fmt.Errorf("unable to scan ad: %w", err)
		}

		ads = append(ads, ad)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("unable to read ads: %w", err)
	}

	return ads, nil
}

// GetAdByID returns a single ad, or dao.ErrNotFound.
func (d *DAO) GetAdByID(ctx context.Context, id domain.AdID) (domain.Ad, error) {
	const query = `SELECT ` + adColumns + ` FROM ads WHERE id = $1`

	ad, err := scanAd(d.runner().QueryRowContext(ctx, query, int64(id)))
	if err != nil {
		return domain.Ad{}, fmt.Errorf("unable to get ad: %w", err)
	}

	return ad, nil
}

// CreateAd inserts an ad and returns its generated identifier.
func (d *DAO) CreateAd(ctx context.Context, req adsdao.CreateAdRequest) (domain.AdID, error) {
	const query = `
		INSERT INTO ads (title, price_cents, photo_url, user_id)
		VALUES ($1, $2, $3, $4::uuid)
		RETURNING id`

	var id domain.AdID
	err := d.runner().QueryRowContext(ctx, query, req.Title, req.PriceCents, req.PhotoURL, string(req.OwnerID)).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("unable to create ad: %w", translateInsertError(err))
	}

	return id, nil
}

// CreateAds inserts every ad in a single statement and returns the generated identifiers in the order of reqs.
//
// The rows are passed as one array per column and expanded with unnest, so the statement always has 4 parameters
// whatever the number of ads (PostgreSQL caps a statement at 65535 parameters).
func (d *DAO) CreateAds(ctx context.Context, reqs []adsdao.CreateAdRequest) ([]domain.AdID, error) {
	if len(reqs) == 0 {
		return []domain.AdID{}, nil
	}

	// Rows are inserted in the order of reqs (ORDER BY ord), so the sequence hands them increasing identifiers.
	// RETURNING itself does not guarantee any order, which is why the identifiers are sorted below.
	const query = `
		INSERT INTO ads (title, price_cents, photo_url, user_id)
		SELECT t.title, t.price_cents, t.photo_url, t.user_id
		FROM unnest($1::text[], $2::bigint[], $3::text[], $4::uuid[])
			WITH ORDINALITY AS t(title, price_cents, photo_url, user_id, ord)
		ORDER BY t.ord
		RETURNING id`

	titles := make([]string, len(reqs))
	pricesCents := make([]int64, len(reqs))
	photoURLs := make([]string, len(reqs))
	ownerIDs := make([]string, len(reqs))
	for i, req := range reqs {
		titles[i] = req.Title
		pricesCents[i] = req.PriceCents
		photoURLs[i] = req.PhotoURL
		ownerIDs[i] = string(req.OwnerID)
	}

	rows, err := d.runner().QueryContext(ctx, query, titles, pricesCents, photoURLs, ownerIDs)
	if err != nil {
		return nil, fmt.Errorf("unable to create ads: %w", translateInsertError(err))
	}
	defer func() { _ = rows.Close() }()

	ids := make([]domain.AdID, 0, len(reqs))
	for rows.Next() {
		var id domain.AdID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("unable to read created ad id: %w", err)
		}

		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("unable to create ads: %w", translateInsertError(err))
	}

	if len(ids) != len(reqs) {
		return nil, fmt.Errorf("unable to create ads: %d ads requested, %d created", len(reqs), len(ids))
	}

	slices.Sort(ids)

	return ids, nil
}

// CountRecentAds returns how many ads the owner created in the last window, whatever the way they were created. The
// window is evaluated with the database clock, the one that sets created_at.
func (d *DAO) CountRecentAds(ctx context.Context, ownerID domain.UserID, window time.Duration) (int, error) {
	const query = `
		SELECT count(*)
		FROM ads
		WHERE user_id = $1::uuid
		  AND created_at > now() - make_interval(secs => $2)`

	var count int
	if err := d.runner().QueryRowContext(ctx, query, string(ownerID), window.Seconds()).Scan(&count); err != nil {
		return 0, fmt.Errorf("unable to count recent ads: %w", err)
	}

	return count, nil
}

// LockOwnerPublications takes a transaction-level advisory lock keyed on the owner. PostgreSQL releases it on
// commit or rollback, so it must be called inside a transaction: outside of one it would be released at once.
func (d *DAO) LockOwnerPublications(ctx context.Context, ownerID domain.UserID) error {
	if d.tx == nil {
		return errors.New("unable to lock owner publications outside a transaction")
	}

	const query = `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`

	if _, err := d.tx.ExecContext(ctx, query, "ads.publications:"+string(ownerID)); err != nil {
		return fmt.Errorf("unable to lock owner publications: %w", err)
	}

	return nil
}

// translateInsertError maps the PostgreSQL errors an insert can raise to the DAO sentinel errors.
func translateInsertError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return adsdao.ErrUnknownOwner
	}

	return err
}

// DeleteAdByID deletes a single ad owned by ownerID, or returns dao.ErrNotFound or dao.ErrNotOwner.
//
// The ownership is checked by the DELETE itself, so an ad can never be deleted by someone else, even if it changes
// hands between two statements. The second query only tells why nothing was deleted.
func (d *DAO) DeleteAdByID(ctx context.Context, id domain.AdID, ownerID domain.UserID) error {
	const deleteQuery = `DELETE FROM ads WHERE id = $1 AND user_id = $2::uuid`

	res, err := d.runner().ExecContext(ctx, deleteQuery, int64(id), string(ownerID))
	if err != nil {
		return fmt.Errorf("unable to delete ad: %w", err)
	}

	deleted, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("unable to count deleted ads: %w", err)
	}

	if deleted > 0 {
		return nil
	}

	const existsQuery = `SELECT EXISTS (SELECT 1 FROM ads WHERE id = $1)`

	var exists bool
	if err := d.runner().QueryRowContext(ctx, existsQuery, int64(id)).Scan(&exists); err != nil {
		return fmt.Errorf("unable to check whether ad exists: %w", err)
	}

	if exists {
		return fmt.Errorf("unable to delete ad: %w", adsdao.ErrNotOwner)
	}

	return fmt.Errorf("unable to delete ad: %w", adsdao.ErrNotFound)
}

func scanAd(row *sql.Row) (domain.Ad, error) {
	var ad domain.Ad
	if err := row.Scan(&ad.ID, &ad.Title, &ad.Price, &ad.PhotoURL, &ad.UserID, &ad.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Ad{}, adsdao.ErrNotFound
		}

		return domain.Ad{}, err
	}

	return ad, nil
}
