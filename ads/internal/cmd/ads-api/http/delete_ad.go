package http

import (
	"errors"
	"net/http"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/middleware"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/problem"
)

// handlerDeleteAd serves DELETE /ads/{adID}. Only the owner of the ad can delete it.
func handlerDeleteAd(deleteAd usecase.DeleteAdByIDFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		adID, err := adIDFromURL(r)
		if err != nil {
			problem.Write(rw, r, problemInvalidAdID, err.Error())
			return
		}

		if err := deleteAd(r.Context(), adID, middleware.UserIDFromRequest(r)); err != nil {
			switch {
			case errors.Is(err, adsdao.ErrNotFound):
				problem.Write(rw, r, problemAdNotFound, "")
			case errors.Is(err, adsdao.ErrNotOwner):
				problem.Write(rw, r, problemNotAdOwner, "")
			default:
				problem.WriteInternal(rw, r, err)
			}

			return
		}

		rw.WriteHeader(http.StatusNoContent)
	}
}
