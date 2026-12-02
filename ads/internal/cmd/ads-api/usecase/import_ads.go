package usecase

import (
	"context"
	"fmt"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	usersclient "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg"
)

type (
	// ImportAdsFunc creates every ad of the request for the calling user, all or nothing: when it fails, no ad is
	// created, so the import can be safely retried. It returns the identifiers in the order of the request. It fails
	// with adsdao.ErrUnknownOwner when the identity service does not know the user.
	ImportAdsFunc func(ctx context.Context, req ImportAdsRequest) ([]domain.AdID, error)

	// ImportAdsRequest describes the ads to import. OwnerID is the authenticated user: a caller can never import ads on behalf of someone else.
	ImportAdsRequest struct {
		OwnerID domain.UserID
		Ads     []ImportedAd
	}

	// ImportedAd is one ad of an import.
	ImportedAd struct {
		Title      string
		PriceCents int64
		PhotoURL   string
	}

	importAds struct {
		adDAO      adsdao.DAO
		userClient usersclient.UserClient
	}
)

// NewImportAdsFunc returns an ImportAdsFunc backed by the given DAO and identity service client.
func NewImportAdsFunc(adDAO adsdao.DAO, userClient usersclient.UserClient) ImportAdsFunc {
	return importAds{adDAO: adDAO, userClient: userClient}.importAds
}

func (uc importAds) importAds(ctx context.Context, req ImportAdsRequest) ([]domain.AdID, error) {
	if len(req.Ads) == 0 {
		return []domain.AdID{}, nil
	}

	if err := ensureOwnerExists(ctx, uc.userClient, req.OwnerID); err != nil {
		return nil, fmt.Errorf("unable to import ads: %w", err)
	}

	ads := make([]adsdao.CreateAdRequest, len(req.Ads))
	for i, ad := range req.Ads {
		ads[i] = adsdao.CreateAdRequest{
			Title:      ad.Title,
			PriceCents: ad.PriceCents,
			PhotoURL:   ad.PhotoURL,
			OwnerID:    req.OwnerID,
		}
	}

	tx, err := uc.adDAO.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("unable to import ads: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	ids, err := tx.CreateAds(ctx, ads)
	if err != nil {
		return nil, fmt.Errorf("unable to import ads: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("unable to import ads: %w", err)
	}

	return ids, nil
}
