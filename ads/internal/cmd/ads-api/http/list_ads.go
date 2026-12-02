package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/problem"
)

type listAdsItem struct {
	ID    int64   `json:"id"`
	Title string  `json:"title"`
	Price float64 `json:"price"`
	// PriceCents is the price in euro cents, kept for clients that have not moved to Price yet.
	//
	// Deprecated: use Price. Removed from the API once web and mobile clients have migrated.
	PriceCents int64     `json:"price_cents"`
	PhotoURL   string    `json:"photo_url"`
	UserID     string    `json:"user_id"`
	CreatedAt  time.Time `json:"created_at"`
}

type listAdsResponse struct {
	Ads []listAdsItem `json:"ads"`
}

func adToListAdsItem(a domain.Ad) listAdsItem {
	return listAdsItem{
		ID:         int64(a.ID),
		Title:      a.Title,
		Price:      centsToEuros(a.Price),
		PriceCents: a.Price,
		PhotoURL:   a.PhotoURL,
		UserID:     a.UserID.String(),
		CreatedAt:  a.CreatedAt.UTC(),
	}
}

// priceFilterCents returns the price bound in cents described by the query parameter name, in euros, and its
// deprecated counterpart name_cents, in cents. When both are given they must describe the same amount (see
// resolvePriceCents). When none is given the bound is 0, which means no bound.
func priceFilterCents(q url.Values, name string) (int64, error) {
	var price *json.Number
	if raw := q.Get(name); raw != "" {
		n := json.Number(raw)
		price = &n
	}

	var priceCents *int64
	if raw := q.Get(name + "_cents"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("%s_cents %q is not an integer", name, raw)
		}

		priceCents = &v
	}

	cents, err := resolvePriceCents(price, priceCents)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}

	return cents, nil
}

func handlerListAds(listAds usecase.ListAdsFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()

		req := usecase.ListAdsRequest{
			Title: q.Get("title"),
		}

		if raw := q.Get("user_id"); raw != "" {
			ownerID := domain.UserID(raw)
			req.OwnerID = ownerID
		}

		minPriceCents, err := priceFilterCents(q, "min_price")
		if err != nil {
			problem.Write(rw, r, problemInvalidQuery, err.Error())
			return
		}

		maxPriceCents, err := priceFilterCents(q, "max_price")
		if err != nil {
			problem.Write(rw, r, problemInvalidQuery, err.Error())
			return
		}

		req.MinPriceCents = minPriceCents
		req.MaxPriceCents = maxPriceCents

		ads, err := listAds(r.Context(), req)
		if err != nil {
			problem.WriteInternal(rw, r, err)
			return
		}

		items := make([]listAdsItem, 0, len(ads))
		for _, a := range ads {
			items = append(items, adToListAdsItem(a))
		}

		rw.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(rw).Encode(listAdsResponse{Ads: items})
	}
}
