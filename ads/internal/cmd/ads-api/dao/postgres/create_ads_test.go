package postgres

import (
	"context"
	"database/sql/driver"
	"errors"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

// passthroughConverter hands every argument to sqlmock as is. The default converter of database/sql rejects slices,
// while the pgx driver used in production encodes them as PostgreSQL arrays.
type passthroughConverter struct{}

func (passthroughConverter) ConvertValue(v any) (driver.Value, error) { return v, nil }

func newArrayMockDAO(t *testing.T) (*DAO, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.ValueConverterOption(passthroughConverter{}))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return &DAO{db: db}, mock
}

func TestCreateAds(t *testing.T) {
	ctx := context.Background()
	reqs := []adsdao.CreateAdRequest{
		{Title: "bike", PriceCents: 5000, PhotoURL: "https://example.com/bike.jpg", OwnerID: "user-1"},
		{Title: "scooter", PriceCents: 8000, PhotoURL: "https://example.com/scooter.jpg", OwnerID: "user-1"},
		{Title: "car", PriceCents: 200000, PhotoURL: "https://example.com/car.jpg", OwnerID: "user-1"},
	}
	wantArgs := []driver.Value{
		[]string{"bike", "scooter", "car"},
		[]int64{5000, 8000, 200000},
		[]string{"https://example.com/bike.jpg", "https://example.com/scooter.jpg", "https://example.com/car.jpg"},
		[]string{"user-1", "user-1", "user-1"},
	}

	t.Run("inserts every ad in a single statement and returns the IDs in request order", func(t *testing.T) {
		dao, mock := newArrayMockDAO(t)
		mock.ExpectQuery(`INSERT INTO ads .* SELECT .* FROM unnest\(\$1::text\[\], \$2::bigint\[\], \$3::text\[\], \$4::uuid\[\]\)`).
			WithArgs(wantArgs...).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(12)).AddRow(int64(10)).AddRow(int64(11)))

		got, err := dao.CreateAds(ctx, reqs)

		require.NoError(t, err)
		assert.Equal(t, []domain.AdID{10, 11, 12}, got)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("does not query the database when there is nothing to insert", func(t *testing.T) {
		dao, mock := newArrayMockDAO(t)

		got, err := dao.CreateAds(ctx, nil)

		require.NoError(t, err)
		assert.Empty(t, got)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("returns ErrUnknownOwner on FK violation", func(t *testing.T) {
		dao, mock := newArrayMockDAO(t)
		mock.ExpectQuery("INSERT").WithArgs(wantArgs...).WillReturnError(&pgconn.PgError{Code: "23503"})

		_, err := dao.CreateAds(ctx, reqs)

		assert.ErrorIs(t, err, adsdao.ErrUnknownOwner)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("returns error on other failures", func(t *testing.T) {
		dao, mock := newArrayMockDAO(t)
		boom := errors.New("db down")
		mock.ExpectQuery("INSERT").WithArgs(wantArgs...).WillReturnError(boom)

		_, err := dao.CreateAds(ctx, reqs)

		assert.ErrorIs(t, err, boom)
		assert.NotErrorIs(t, err, adsdao.ErrUnknownOwner)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("returns an error when fewer ads than requested are created", func(t *testing.T) {
		dao, mock := newArrayMockDAO(t)
		mock.ExpectQuery("INSERT").WithArgs(wantArgs...).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(10)))

		_, err := dao.CreateAds(ctx, reqs)

		require.Error(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
