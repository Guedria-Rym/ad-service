package problem_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/problem"
)

func TestWrite(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/ads", nil)
	notFound := problem.Type{URI: "/problems/ad-not-found", Title: "The ad does not exist", Status: http.StatusNotFound}

	problem.Write(rec, req, notFound, "ad 42 was deleted")

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Equal(t, problem.ContentType, rec.Header().Get("Content-Type"))

	var got problem.Details
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&got))
	assert.Equal(t, problem.Details{
		Type:     "/problems/ad-not-found",
		Title:    "The ad does not exist",
		Status:   http.StatusNotFound,
		Detail:   "ad 42 was deleted",
		Instance: "/ads",
	}, got)
}

func TestWriteInternal(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ads/1", nil)

	problem.WriteInternal(rec, req, errors.New(`pq: relation "ads" does not exist`))

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.NotContains(t, rec.Body.String(), "relation", "internal errors must not leak to the client")

	var got problem.Details
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&got))
	assert.Equal(t, "about:blank", got.Type)
	assert.Empty(t, got.Detail)
}
