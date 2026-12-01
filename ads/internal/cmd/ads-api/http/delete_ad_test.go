package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

func newDeleteAdServer(fn usecase.DeleteAdByIDFunc) *httptest.Server {
	mux := http.NewServeMux()
	mux.Handle("DELETE /ads/{adID}", handlerDeleteAd(fn))

	return httptest.NewServer(mux)
}

func deleteRequest(t *testing.T, url string) *http.Response {
	t.Helper()

	req, err := http.NewRequest(http.MethodDelete, url, nil)
	require.NoError(t, err)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })

	return resp
}

func TestHandlerDeleteAd(t *testing.T) {
	t.Run("returns 204 and passes the ad ID to the usecase", func(t *testing.T) {
		var received domain.AdID
		srv := newDeleteAdServer(func(_ context.Context, id domain.AdID) error {
			received = id
			return nil
		})
		defer srv.Close()

		resp := deleteRequest(t, srv.URL+"/ads/42")

		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
		assert.Equal(t, domain.AdID(42), received)
	})

	t.Run("returns 400 when adID is not a number", func(t *testing.T) {
		srv := newDeleteAdServer(func(_ context.Context, _ domain.AdID) error {
			t.Fatal("usecase should not be called")
			return nil
		})
		defer srv.Close()

		resp := deleteRequest(t, srv.URL+"/ads/not-a-number")

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	for name, tc := range map[string]struct {
		err    error
		status int
	}{
		"returns 404 when ad does not exist":      {err: adsdao.ErrNotFound, status: http.StatusNotFound},
		"returns 500 on unexpected usecase error": {err: errors.New("db down"), status: http.StatusInternalServerError},
	} {
		t.Run(name, func(t *testing.T) {
			srv := newDeleteAdServer(func(_ context.Context, _ domain.AdID) error {
				return tc.err
			})
			defer srv.Close()

			resp := deleteRequest(t, srv.URL+"/ads/42")

			assert.Equal(t, tc.status, resp.StatusCode)
		})
	}
}

func TestRouter_DeleteAdRequiresAuth(t *testing.T) {
	called := false
	srv := httptest.NewServer(NewRouter(Usecases{
		DeleteAdById: func(_ context.Context, _ domain.AdID) error {
			called = true

			return nil
		},
	}))
	defer srv.Close()

	resp := deleteRequest(t, srv.URL+"/ads/42")

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	assert.False(t, called, "the usecase must not run for an unauthenticated request")
}
