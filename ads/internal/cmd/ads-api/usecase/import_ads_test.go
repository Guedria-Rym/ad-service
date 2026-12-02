package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	mockdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao/mock"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

func TestImportAds(t *testing.T) {
	ctx := context.Background()
	req := usecase.ImportAdsRequest{
		OwnerID: "user-1",
		Ads: []usecase.ImportedAd{
			{Title: "bike", PriceCents: 5000, PhotoURL: "https://example.com/bike.jpg"},
			{Title: "scooter", PriceCents: 8000, PhotoURL: "https://example.com/scooter.jpg"},
		},
	}
	daoReqs := []adsdao.CreateAdRequest{
		{Title: "bike", PriceCents: 5000, PhotoURL: "https://example.com/bike.jpg", OwnerID: "user-1"},
		{Title: "scooter", PriceCents: 8000, PhotoURL: "https://example.com/scooter.jpg", OwnerID: "user-1"},
	}

	t.Run("creates every ad in one call inside a committed transaction", func(t *testing.T) {
		m := mockdao.New(t)
		m.On("Begin", ctx).Return(nil).Once()
		m.On("CreateAds", ctx, daoReqs).Return([]domain.AdID{10, 11}, nil).Once()
		m.On("Commit").Return(nil).Once()
		m.On("Rollback").Return(nil).Maybe()

		got, err := usecase.NewImportAdsFunc(m, knownOwner(t, ctx, req.OwnerID))(ctx, req)

		require.NoError(t, err)
		assert.Equal(t, []domain.AdID{10, 11}, got)
	})

	t.Run("rolls back and does not commit when the insert fails", func(t *testing.T) {
		m := mockdao.New(t)
		boom := errors.New("db down")
		m.On("Begin", ctx).Return(nil).Once()
		m.On("CreateAds", ctx, daoReqs).Return(nil, boom).Once()
		m.On("Rollback").Return(nil).Once()

		_, err := usecase.NewImportAdsFunc(m, knownOwner(t, ctx, req.OwnerID))(ctx, req)

		assert.ErrorIs(t, err, boom)
		m.AssertNotCalled(t, "Commit")
	})

	t.Run("returns the error when the commit fails", func(t *testing.T) {
		m := mockdao.New(t)
		boom := errors.New("commit failed")
		m.On("Begin", ctx).Return(nil).Once()
		m.On("CreateAds", ctx, daoReqs).Return([]domain.AdID{10, 11}, nil).Once()
		m.On("Commit").Return(boom).Once()
		m.On("Rollback").Return(nil).Once()

		got, err := usecase.NewImportAdsFunc(m, knownOwner(t, ctx, req.OwnerID))(ctx, req)

		assert.ErrorIs(t, err, boom)
		assert.Nil(t, got)
	})

	t.Run("returns the error when the transaction cannot be opened", func(t *testing.T) {
		m := mockdao.New(t)
		boom := errors.New("pool exhausted")
		m.On("Begin", ctx).Return(boom).Once()

		_, err := usecase.NewImportAdsFunc(m, knownOwner(t, ctx, req.OwnerID))(ctx, req)

		assert.ErrorIs(t, err, boom)
		m.AssertNotCalled(t, "CreateAds")
	})

	t.Run("does not touch the database when there is nothing to import", func(t *testing.T) {
		m := mockdao.New(t)

		got, err := usecase.NewImportAdsFunc(m, knownOwner(t, ctx, req.OwnerID))(ctx, usecase.ImportAdsRequest{OwnerID: "user-1"})

		require.NoError(t, err)
		assert.Empty(t, got)
	})
}
