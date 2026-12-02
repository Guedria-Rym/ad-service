package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/middleware"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/problem"
)

type importAdsBody struct {
	Ads []createAdBody `json:"ads"`
}

type importAdsResponse struct {
	IDs []int64 `json:"ids"`
}

func handlerImportAds(importAds usecase.ImportAdsFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		var body importAdsBody
		err := decodeBody(r, &body)
		if err != nil {
			problem.Write(rw, r, problemInvalidBody, err.Error())
			return
		}

		ads := make([]usecase.ImportedAd, len(body.Ads))
		for i, item := range body.Ads {
			priceCents, err := item.priceCents()
			if err != nil {
				problem.Write(rw, r, problemInvalidPrice, fmt.Sprintf("ad %d: %s", i, err))
				return
			}

			ads[i] = usecase.ImportedAd{
				Title:      item.Title,
				PriceCents: priceCents,
				PhotoURL:   item.PhotoURL,
			}
		}

		adIDs, err := importAds(r.Context(), usecase.ImportAdsRequest{
			OwnerID: domain.UserID(middleware.UserIDFromRequest(r)),
			Ads:     ads,
		})
		if err != nil {
			if errors.Is(err, adsdao.ErrUnknownOwner) {
				// The owner of the ads does not exist: the request is invalid, not a server failure.
				problem.Write(rw, r, problemUnknownOwner, "")
			} else {
				problem.WriteInternal(rw, r, err)
			}

			return
		}

		ids := make([]int64, len(adIDs))
		for i, id := range adIDs {
			ids[i] = int64(id)
		}

		rw.Header().Set("Content-Type", "application/json")
		rw.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(rw).Encode(importAdsResponse{IDs: ids})
	}
}
