package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/middleware"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/problem"
)

const deleteRequester = "00000000-0000-0000-0000-000000000001"

func newDeleteAdServer(fn usecase.DeleteAdByIDFunc) *httptest.Server {
	mux := http.NewServeMux()
	mux.Handle("DELETE /ads/{adID}", middleware.RequireAuth(handlerDeleteAd(fn)))

	return httptest.NewServer(mux)
}

func deleteRequest(t *testing.T, url, authHeader string) *http.Response {
	t.Helper()

	req, err := http.NewRequest(http.MethodDelete, url, nil)
	require.NoError(t, err)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })

	return resp
}

func TestHandlerDeleteAd(t *testing.T) {
	t.Run("returns 204 and passes the ad ID and the authenticated user to the usecase", func(t *testing.T) {
		var (
			receivedID        domain.AdID
			receivedRequester domain.UserID
		)
		srv := newDeleteAdServer(func(_ context.Context, id domain.AdID, requesterID domain.UserID) error {
			receivedID, receivedRequester = id, requesterID
			return nil
		})
		defer srv.Close()

		resp := deleteRequest(t, srv.URL+"/ads/42", deleteRequester)

		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
		assert.Equal(t, domain.AdID(42), receivedID)
		assert.Equal(t, domain.UserID(deleteRequester), receivedRequester)
	})

	t.Run("returns 400 when adID is not a number", func(t *testing.T) {
		srv := newDeleteAdServer(func(_ context.Context, _ domain.AdID, _ domain.UserID) error {
			t.Fatal("usecase should not be called")
			return nil
		})
		defer srv.Close()

		resp := deleteRequest(t, srv.URL+"/ads/not-a-number", deleteRequester)

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("returns 403 when the ad belongs to another user", func(t *testing.T) {
		srv := newDeleteAdServer(func(_ context.Context, _ domain.AdID, _ domain.UserID) error {
			return adsdao.ErrNotOwner
		})
		defer srv.Close()

		resp := deleteRequest(t, srv.URL+"/ads/42", deleteRequester)

		assert.Equal(t, http.StatusForbidden, resp.StatusCode)

		var got problem.Details
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&got))
		assert.Equal(t, problemNotAdOwner.URI, got.Type)
	})

	for name, tc := range map[string]struct {
		err    error
		status int
	}{
		"returns 404 when ad does not exist":      {err: adsdao.ErrNotFound, status: http.StatusNotFound},
		"returns 500 on unexpected usecase error": {err: errors.New("db down"), status: http.StatusInternalServerError},
	} {
		t.Run(name, func(t *testing.T) {
			srv := newDeleteAdServer(func(_ context.Context, _ domain.AdID, _ domain.UserID) error {
				return tc.err
			})
			defer srv.Close()

			resp := deleteRequest(t, srv.URL+"/ads/42", deleteRequester)

			assert.Equal(t, tc.status, resp.StatusCode)
		})
	}
}

func TestRouter_DeleteAdRequiresAuth(t *testing.T) {
	called := false
	srv := httptest.NewServer(NewRouter(Usecases{
		DeleteAdById: func(_ context.Context, _ domain.AdID, _ domain.UserID) error {
			called = true

			return nil
		},
	}))
	defer srv.Close()

	resp := deleteRequest(t, srv.URL+"/ads/42", "")

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	assert.False(t, called, "the usecase must not run for an unauthenticated request")
}
