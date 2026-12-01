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

func TestDeleteAdByID(t *testing.T) {
	ctx := context.Background()
	requester := domain.UserID("user-1")

	t.Run("deletes the ad on behalf of the requester", func(t *testing.T) {
		m := mockdao.New(t)
		m.On("DeleteAdByID", ctx, domain.AdID(42), requester).Return(nil)

		err := usecase.NewDeleteAdByIDFunc(m)(ctx, 42, requester)

		require.NoError(t, err)
	})

	t.Run("error no ad found", func(t *testing.T) {
		m := mockdao.New(t)
		m.On("DeleteAdByID", ctx, domain.AdID(99), requester).Return(adsdao.ErrNotFound)

		err := usecase.NewDeleteAdByIDFunc(m)(ctx, 99, requester)

		assert.ErrorIs(t, err, adsdao.ErrNotFound)
	})

	t.Run("error ad owned by another user", func(t *testing.T) {
		m := mockdao.New(t)
		m.On("DeleteAdByID", ctx, domain.AdID(42), requester).Return(adsdao.ErrNotOwner)

		err := usecase.NewDeleteAdByIDFunc(m)(ctx, 42, requester)

		assert.ErrorIs(t, err, adsdao.ErrNotOwner)
	})

	t.Run("error from dao", func(t *testing.T) {
		m := mockdao.New(t)
		dbErr := errors.New("connection reset")
		m.On("DeleteAdByID", ctx, domain.AdID(1), requester).Return(dbErr)

		err := usecase.NewDeleteAdByIDFunc(m)(ctx, 1, requester)

		assert.ErrorIs(t, err, dbErr)
	})
}
