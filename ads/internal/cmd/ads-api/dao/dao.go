package dao

import (
	"context"
	"time"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

// Store reads and writes ads. It is implemented both by the DAO, where every call is its own transaction, and by a Tx opened from it.
type Store interface {
	// CreateAd inserts an ad and returns its generated identifier.
	CreateAd(ctx context.Context, req CreateAdRequest) (domain.AdID, error)
	// CreateAds inserts several ads in a single statement, so either all of them are created or none is. It returns
	// the generated identifiers in the order of reqs.
	CreateAds(ctx context.Context, reqs []CreateAdRequest) ([]domain.AdID, error)
	// GetAdByID returns a single ad, or ErrNotFound.
	GetAdByID(ctx context.Context, id domain.AdID) (domain.Ad, error)
	// SearchAds returns all ads matching the filters.
	SearchAds(ctx context.Context, req SearchAdsRequest) ([]domain.Ad, error)
	// DeleteAdByID deletes a single ad owned by ownerID. It returns ErrNotFound when no ad has this identifier, and
	// ErrNotOwner when the ad belongs to another user.
	DeleteAdByID(ctx context.Context, id domain.AdID, ownerID domain.UserID) error
	// CountRecentAds returns how many ads the owner created in the last window, through CreateAd or CreateAds.
	CountRecentAds(ctx context.Context, ownerID domain.UserID, window time.Duration) (int, error)
}

// DAO stores and retrieves ads.
type DAO interface {
	Store
	// Begin opens a transaction. Every call made on the returned Tx is part of it, and the caller must end it with Commit or Rollback.
	Begin(ctx context.Context) (Tx, error)
}

// Tx is a Store scoped to an opened transaction.
type Tx interface {
	Store
	// LockOwnerPublications blocks until no other transaction holds the publication lock of the owner, then holds it
	// until this transaction ends. It serializes the publications of a single user, so that a count followed by an
	// insert cannot be raced by a concurrent request of the same user.
	LockOwnerPublications(ctx context.Context, ownerID domain.UserID) error
	// Commit applies every change made through the transaction.
	Commit() error
	// Rollback discards every change made through the transaction. Calling it on an already committed transaction does nothing, so `defer func() { _ = tx.Rollback() }()` is a safe guard.
	Rollback() error
}

// SearchAdsRequest describes an ad search. Nil pointers and empty strings mean "no filter on this field".
type SearchAdsRequest struct {
	OwnerID       domain.UserID
	MinPriceCents int64
	MaxPriceCents int64
	Title         string
}

// CreateAdRequest carries the data needed to create an ad.
type CreateAdRequest struct {
	Title      string
	PriceCents int64
	PhotoURL   string
	OwnerID    domain.UserID
}

const (
	// ErrNotFound is returned when no ad matches the requested identifier.
	ErrNotFound sentinelError = "ad not found"
	// ErrUnknownOwner is returned when the owner of an ad is unknown to the identity service. The database cannot
	// detect it: users live in another service, so there is no foreign key on ads.user_id.
	ErrUnknownOwner sentinelError = "unknown owner"
	// ErrNotOwner is returned when a user acts on an ad that belongs to another user.
	ErrNotOwner sentinelError = "ad owned by another user"
)

type sentinelError string

// Error implements the error interface.
func (e sentinelError) Error() string { return string(e) }
