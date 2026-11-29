package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/middleware"
)

type createAdBody struct {
	Title string `json:"title"`
	// Price is the price in euros. It is read as a json.Number so that it is converted to cents without float rounding.
	Price *json.Number `json:"price,omitempty"`
	// PriceCents is the price in euro cents, kept for clients that have not moved to Price yet.
	//
	// Deprecated: use Price. Removed from the API once web and mobile clients have migrated.
	PriceCents *int64 `json:"price_cents,omitempty"`
	PhotoURL   string `json:"photo_url"`
}

// priceCents returns the amount in cents described by the body, see resolvePriceCents.
func (b createAdBody) priceCents() (int64, error) {
	return resolvePriceCents(b.Price, b.PriceCents)
}

type createAdResponse struct {
	ID int64 `json:"id"`
}

// handlerCreateAd serves POST /ads.
func handlerCreateAd(createAd usecase.CreateAdFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		var body createAdBody
		if err := decodeBody(r, &body); err != nil {
			rw.WriteHeader(http.StatusBadRequest)
			return
		}

		priceCents, err := body.priceCents()
		if err != nil {
			rw.WriteHeader(http.StatusBadRequest)
			return
		}

		adID, err := createAd(r.Context(), usecase.CreateAdRequest{
			Title:      body.Title,
			PriceCents: priceCents,
			PhotoURL:   body.PhotoURL,
			OwnerID:    middleware.UserIDFromHeader(r),
		})
		if err != nil {
			if errors.Is(err, usecase.ErrQuotaExceeded) {
				rw.WriteHeader(http.StatusTooManyRequests)
			} else {
				rw.WriteHeader(http.StatusInternalServerError)
			}

			return
		}

		rw.Header().Set("Content-Type", "application/json")
		rw.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(rw).Encode(createAdResponse{ID: int64(adID)})
	}
}
