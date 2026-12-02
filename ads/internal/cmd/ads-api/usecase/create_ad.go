package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	usersclient "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg"
)

const (
	// MaxPublishedAds is the number of ads a user can own, created within PublicationQuotaWindow, for CreateAd to
	// accept a new one. Every recent ad counts, imported ones included, but the bulk import itself is never limited.
	MaxPublishedAds = 5
	// PublicationQuotaWindow is the rolling window of the publication quota.
	PublicationQuotaWindow = 24 * time.Hour
)

// ErrQuotaExceeded is returned when the user already published MaxPublishedAds ads within PublicationQuotaWindow.
var ErrQuotaExceeded = errors.New("ad publication quota exceeded")

type (
	// CreateAdFunc creates an ad owned by the calling user. It fails with adsdao.ErrUnknownOwner when the identity
	// service does not know the user, and with ErrQuotaExceeded when the user already published MaxPublishedAds ads
	// within the last PublicationQuotaWindow.
	CreateAdFunc func(ctx context.Context, req CreateAdRequest) (domain.AdID, error)

	// CreateAdRequest describes the ad to create. OwnerID is the authenticated user: a caller can never create an ad on behalf of someone else.
	CreateAdRequest struct {
		Title      string
		PriceCents int64
		PhotoURL   string
		OwnerID    domain.UserID
	}

	createAd struct {
		adDAO      adsdao.DAO
		userClient usersclient.UserClient
	}
)

// NewCreateAdFunc returns a CreateAdFunc backed by the given DAO and identity service client.
func NewCreateAdFunc(adDAO adsdao.DAO, userClient usersclient.UserClient) CreateAdFunc {
	return createAd{adDAO: adDAO, userClient: userClient}.createAd
}

func (uc createAd) createAd(ctx context.Context, req CreateAdRequest) (domain.AdID, error) {
	// Checked before opening the transaction, so the owner lock is never held during a network call.
	if err := ensureOwnerExists(ctx, uc.userClient, req.OwnerID); err != nil {
		return 0, fmt.Errorf("unable to create ad: %w", err)
	}

	tx, err := uc.adDAO.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("unable to create ad: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Without the lock, concurrent requests of the same user could all count MaxPublishedAds-1 ads and all insert.
	if err := tx.LockOwnerPublications(ctx, req.OwnerID); err != nil {
		return 0, fmt.Errorf("unable to create ad: %w", err)
	}

	published, err := tx.CountRecentAds(ctx, req.OwnerID, PublicationQuotaWindow)
	if err != nil {
		return 0, fmt.Errorf("unable to create ad: %w", err)
	}

	if published >= MaxPublishedAds {
		return 0, fmt.Errorf("unable to create ad: %w: %d ads published in the last %s", ErrQuotaExceeded, published, PublicationQuotaWindow)
	}

	adID, err := tx.CreateAd(ctx, adsdao.CreateAdRequest{
		Title:      req.Title,
		PriceCents: req.PriceCents,
		PhotoURL:   req.PhotoURL,
		OwnerID:    req.OwnerID,
	})
	if err != nil {
		return 0, fmt.Errorf("unable to create ad: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("unable to create ad: %w", err)
	}

	return adID, nil
}
