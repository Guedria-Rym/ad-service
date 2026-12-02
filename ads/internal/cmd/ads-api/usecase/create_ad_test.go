package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao/mock"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

func TestCreateAd(t *testing.T) {
	ctx := context.Background()

	ucReq := usecase.CreateAdRequest{
		Title:      "mountain bike",
		PriceCents: 15000,
		PhotoURL:   "https://example.com/bike.jpg",
		OwnerID:    "user-1",
	}
	daoReq := adsdao.CreateAdRequest{
		Title:      "mountain bike",
		PriceCents: 15000,
		PhotoURL:   "https://example.com/bike.jpg",
		OwnerID:    "user-1",
	}

	// expectQuotaCheck sets the expectations shared by every call that reaches the quota check.
	expectQuotaCheck := func(m *mock.Mock, published int) {
		m.On("Begin", ctx).Return(nil).Once()
		m.On("LockOwnerPublications", ctx, ucReq.OwnerID).Return(nil).Once()
		m.On("CountRecentAds", ctx, ucReq.OwnerID, usecase.PublicationQuotaWindow).Return(published, nil).Once()
		m.On("Rollback").Return(nil).Maybe()
	}

	t.Run("nominal", func(t *testing.T) {
		m := mock.New(t)
		expectQuotaCheck(m, 0)
		m.On("CreateAd", ctx, daoReq).Return(domain.AdID(7), nil).Once()
		m.On("Commit").Return(nil).Once()

		got, err := usecase.NewCreateAdFunc(m, knownOwner(t, ctx, ucReq.OwnerID))(ctx, ucReq)

		require.NoError(t, err)
		assert.Equal(t, domain.AdID(7), got)
	})

	t.Run("creates the last ad allowed by the quota", func(t *testing.T) {
		m := mock.New(t)
		expectQuotaCheck(m, usecase.MaxPublishedAds-1)
		m.On("CreateAd", ctx, daoReq).Return(domain.AdID(7), nil).Once()
		m.On("Commit").Return(nil).Once()

		got, err := usecase.NewCreateAdFunc(m, knownOwner(t, ctx, ucReq.OwnerID))(ctx, ucReq)

		require.NoError(t, err)
		assert.Equal(t, domain.AdID(7), got)
	})

	t.Run("returns ErrQuotaExceeded without creating the ad once the quota is reached", func(t *testing.T) {
		m := mock.New(t)
		expectQuotaCheck(m, usecase.MaxPublishedAds)

		_, err := usecase.NewCreateAdFunc(m, knownOwner(t, ctx, ucReq.OwnerID))(ctx, ucReq)

		assert.ErrorIs(t, err, usecase.ErrQuotaExceeded)
		m.AssertNotCalled(t, "CreateAd")
		m.AssertNotCalled(t, "Commit")
	})

	t.Run("error from dao", func(t *testing.T) {
		m := mock.New(t)
		dbErr := errors.New("connection reset")
		expectQuotaCheck(m, 0)
		m.On("CreateAd", ctx, daoReq).Return(domain.AdID(0), dbErr).Once()

		_, err := usecase.NewCreateAdFunc(m, knownOwner(t, ctx, ucReq.OwnerID))(ctx, ucReq)

		require.Error(t, err)
		assert.ErrorIs(t, err, dbErr)
		m.AssertNotCalled(t, "Commit")
	})

	t.Run("error when counting the published ads", func(t *testing.T) {
		m := mock.New(t)
		dbErr := errors.New("connection reset")
		m.On("Begin", ctx).Return(nil).Once()
		m.On("LockOwnerPublications", ctx, ucReq.OwnerID).Return(nil).Once()
		m.On("CountRecentAds", ctx, ucReq.OwnerID, usecase.PublicationQuotaWindow).Return(0, dbErr).Once()
		m.On("Rollback").Return(nil).Once()

		_, err := usecase.NewCreateAdFunc(m, knownOwner(t, ctx, ucReq.OwnerID))(ctx, ucReq)

		assert.ErrorIs(t, err, dbErr)
		m.AssertNotCalled(t, "CreateAd")
	})

	t.Run("error when locking the owner publications", func(t *testing.T) {
		m := mock.New(t)
		dbErr := errors.New("lock timeout")
		m.On("Begin", ctx).Return(nil).Once()
		m.On("LockOwnerPublications", ctx, ucReq.OwnerID).Return(dbErr).Once()
		m.On("Rollback").Return(nil).Once()

		_, err := usecase.NewCreateAdFunc(m, knownOwner(t, ctx, ucReq.OwnerID))(ctx, ucReq)

		assert.ErrorIs(t, err, dbErr)
		m.AssertNotCalled(t, "CountRecentAds")
	})

	t.Run("error when the transaction cannot be opened", func(t *testing.T) {
		m := mock.New(t)
		dbErr := errors.New("pool exhausted")
		m.On("Begin", ctx).Return(dbErr).Once()

		_, err := usecase.NewCreateAdFunc(m, knownOwner(t, ctx, ucReq.OwnerID))(ctx, ucReq)

		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("error when the commit fails", func(t *testing.T) {
		m := mock.New(t)
		dbErr := errors.New("commit failed")
		expectQuotaCheck(m, 0)
		m.On("CreateAd", ctx, daoReq).Return(domain.AdID(7), nil).Once()
		m.On("Commit").Return(dbErr).Once()

		_, err := usecase.NewCreateAdFunc(m, knownOwner(t, ctx, ucReq.OwnerID))(ctx, ucReq)

		assert.ErrorIs(t, err, dbErr)
	})
}
