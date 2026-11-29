package usecase

import (
	"context"
	"fmt"
	"log/slog"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	usersclient "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg"
)

type (
	// GetAdByIDFunc returns a single ad enriched with its owner's username.
	// It fails with adsdao.ErrNotFound when no ad matches the identifier.
	GetAdByIDFunc func(ctx context.Context, id domain.AdID) (AdWithUsername, error)

	// AdWithUsername is an ad together with the nickname of the user who published it.
	// Username is nil when the identity service could not provide it.
	AdWithUsername struct {
		domain.Ad
		Username *string
	}

	getAdByID struct {
		adDAO      adsdao.DAO
		userClient usersclient.UserClient
	}
)

// NewGetAdByIDFunc returns a GetAdByIDFunc backed by the given DAO and identity service client.
func NewGetAdByIDFunc(adDAO adsdao.DAO, userClient usersclient.UserClient) GetAdByIDFunc {
	return getAdByID{adDAO: adDAO, userClient: userClient}.getAdByID
}

func (uc getAdByID) getAdByID(ctx context.Context, id domain.AdID) (AdWithUsername, error) {
	found, err := uc.adDAO.GetAdByID(ctx, id)
	if err != nil {
		return AdWithUsername{}, fmt.Errorf("unable to get ad %s: %w", id, err)
	}

	result := AdWithUsername{Ad: found}

	// The username is a non-essential enrichment: the ad stays readable when the identity service is
	// unavailable or does not know the user, so a failure there must not turn this read into an error.
	user, err := uc.userClient.GetUserByID(ctx, found.UserID)
	if err != nil {
		slog.WarnContext(ctx, "unable to get ad owner username",
			"ad_id", id.String(), "user_id", found.UserID.String(), "error", err)

		return result, nil
	}

	result.Username = &user.Nickname

	return result, nil
}

// TODO: remove this code
// func (uc getAdByID) getAdByIDLegacy(ctx context.Context, id model.AdID) (model.Ad, error) {
// 	ads, err := uc.adDAO.SearchAds(ctx, adsdao.SearchAdsRequest{})
// 	if err != nil {
// 		return model.Ad{}, fmt.Errorf("unable to list ads: %w", err)
// 	}
//
// 	for _, ad := range ads {
// 		if ad.ID == id {
// 			return ad, nil
// 		}
// 	}
//
// 	return model.Ad{}, adsdao.ErrNotFound
// }
