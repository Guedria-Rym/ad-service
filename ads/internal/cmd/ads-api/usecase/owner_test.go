package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	mockdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao/mock"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	usersclient "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg"
	usersapi "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg/api"
	mockusers "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg/mock"
)

// knownOwner returns an identity service client that knows ownerID, for the tests that are not about the owner check.
func knownOwner(t *testing.T, ctx context.Context, ownerID domain.UserID) *mockusers.Mock {
	t.Helper()

	users := mockusers.New(t)
	users.On("GetUserByID", ctx, ownerID).Return(usersclient.User{UserID: ownerID, Nickname: "alice"}, nil).Maybe()

	return users
}

func TestOwnerCheck(t *testing.T) {
	ctx := context.Background()
	ownerID := domain.UserID("user-1")
	unavailable := errors.New("identity service unavailable")

	write := map[string]func(dao *mockdao.Mock, users *mockusers.Mock) error{
		"CreateAd": func(dao *mockdao.Mock, users *mockusers.Mock) error {
			_, err := usecase.NewCreateAdFunc(dao, users)(ctx, usecase.CreateAdRequest{Title: "bike", OwnerID: ownerID})
			return err
		},
		"ImportAds": func(dao *mockdao.Mock, users *mockusers.Mock) error {
			_, err := usecase.NewImportAdsFunc(dao, users)(ctx, usecase.ImportAdsRequest{
				OwnerID: ownerID,
				Ads:     []usecase.ImportedAd{{Title: "bike"}},
			})
			return err
		},
	}

	for name, call := range write {
		t.Run(name+" returns ErrUnknownOwner without touching the database when the user does not exist", func(t *testing.T) {
			dao := mockdao.New(t)
			users := mockusers.New(t)
			users.On("GetUserByID", ctx, ownerID).Return(usersclient.User{}, usersapi.ErrNotFound).Once()

			err := call(dao, users)

			assert.ErrorIs(t, err, adsdao.ErrUnknownOwner)
			dao.AssertNotCalled(t, "Begin")
		})

		t.Run(name+" fails without touching the database when the identity service is unavailable", func(t *testing.T) {
			dao := mockdao.New(t)
			users := mockusers.New(t)
			users.On("GetUserByID", ctx, ownerID).Return(usersclient.User{}, unavailable).Once()

			err := call(dao, users)

			assert.ErrorIs(t, err, unavailable)
			assert.NotErrorIs(t, err, adsdao.ErrUnknownOwner, "an unavailable service must not be reported as an unknown user")
			dao.AssertNotCalled(t, "Begin")
		})
	}
}
