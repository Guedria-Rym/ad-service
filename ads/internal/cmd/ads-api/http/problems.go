package http

import (
	"net/http"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/problem"
)

// Problem types of the ads API. Their URI and title are part of the API contract: clients rely on the URI to tell
// problems apart, so they must not change once published.
var (
	problemInvalidBody = problem.Type{
		URI: "/problems/invalid-body", Title: "The request body is invalid", Status: http.StatusBadRequest,
	}
	problemInvalidPrice = problem.Type{
		URI: "/problems/invalid-price", Title: "The price is invalid", Status: http.StatusBadRequest,
	}
	problemInvalidAdID = problem.Type{
		URI: "/problems/invalid-ad-id", Title: "The ad identifier is invalid", Status: http.StatusBadRequest,
	}
	problemInvalidQuery = problem.Type{
		URI: "/problems/invalid-query", Title: "A query parameter is invalid", Status: http.StatusBadRequest,
	}
	problemUnknownOwner = problem.Type{
		URI: "/problems/unknown-owner", Title: "The owner of the ad does not exist", Status: http.StatusBadRequest,
	}
	problemNotAdOwner = problem.Type{
		URI: "/problems/not-ad-owner", Title: "Only the owner of the ad can do this", Status: http.StatusForbidden,
	}
	problemAdNotFound = problem.Type{
		URI: "/problems/ad-not-found", Title: "The ad does not exist", Status: http.StatusNotFound,
	}
	problemQuotaExceeded = problem.Type{
		URI: "/problems/quota-exceeded", Title: "The ad publication quota is exceeded", Status: http.StatusTooManyRequests,
	}
)
