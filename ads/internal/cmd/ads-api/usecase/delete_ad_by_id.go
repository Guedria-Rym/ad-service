package usecase

import (
	"context"
	"fmt"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

type (
	// DeleteAdByIDFunc deletes a single ad on behalf of requesterID, the authenticated user. Only the owner of an ad
	// can delete it. It fails with dao.ErrNotFound when no ad matches the identifier, and with dao.ErrNotOwner when
	// the ad belongs to another user.
	DeleteAdByIDFunc func(ctx context.Context, id domain.AdID, requesterID domain.UserID) error

	deleteAdByID struct {
		adDAO adsdao.DAO
	}
)

// NewDeleteAdByIDFunc returns a DeleteAdByIDFunc backed by the given DAO.
func NewDeleteAdByIDFunc(adDAO adsdao.DAO) DeleteAdByIDFunc {
	return deleteAdByID{adDAO: adDAO}.deleteAdByID
}

func (uc deleteAdByID) deleteAdByID(ctx context.Context, id domain.AdID, requesterID domain.UserID) error {
	if err := uc.adDAO.DeleteAdByID(ctx, id, requesterID); err != nil {
		return fmt.Errorf("unable to delete ad %s: %w", id, err)
	}

	return nil
}
